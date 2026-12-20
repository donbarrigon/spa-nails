// Package purchasing es el ingreso de las facturas de compra: cada producto
// se guarda al agregarlo, y al cerrar (Close) entran las existencias con su
// costo. Reabrir una compra cerrada no toca el inventario: al cerrarla otra
// vez solo se ajusta la diferencia.
package purchasing

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/history"
	"app/inventory"
	"app/models"
	"app/trash"
)

var (
	errClosed = web.Errorf(http.StatusConflict, "Esta compra está cerrada: solo un administrador la reabre.")
	errBusy   = web.Errorf(http.StatusConflict, "Esa persona ya tiene un ingreso abierto: primero hay que terminarlo.")
)

// Purchases son las compras con sus líneas en el orden en que se agregaron.
func Purchases() *model.Builder[models.Purchase] {
	return model.Query[models.Purchase]().
		WithQuery("lines", func(q *model.Builder[models.PurchaseLine]) *model.Builder[models.PurchaseLine] {
			return q.OrderBy("id")
		})
}

// NormalizeInvoice es el número de factura como se guarda: sin espacios y en
// mayúsculas, para reconocer la misma factura.
func NormalizeInvoice(number string) string {
	return strings.ToUpper(strings.Join(strings.Fields(number), ""))
}

// edit corre change con la compra bloqueada y abierta, y la registra en el
// historial como queda.
func edit(ctx context.Context, id int64, description string, change func(context.Context, *models.Purchase) error) (models.Purchase, error) {
	var purchase models.Purchase
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if purchase, err = Purchases().LockForUpdate().Find(ctx, id); err != nil {
			return err
		}
		if purchase.Status != models.PurchaseOpen {
			return errClosed
		}
		if err := change(ctx, &purchase); err != nil {
			return err
		}
		if purchase, err = Purchases().Find(ctx, id); err != nil {
			return err
		}

		return history.Record(ctx, models.ActionUpdate, &purchase, description)
	})

	return purchase, err
}

// Describe es el nombre de una variante en una orden o factura: "Masglo
// Esmalte · Rojo". Falla si la variante o su producto no existen.
func Describe(ctx context.Context, variantID int64) (string, error) {
	gone := web.Errorf(http.StatusUnprocessableEntity, "Ese producto ya no existe: puede estar en la papelera.")
	variant, err := model.Find[models.ProductVariant](ctx, variantID)
	if db.IsNotFound(err) {
		return "", gone
	}
	if err != nil {
		return "", err
	}
	product, err := model.Find[models.Product](ctx, variant.ProductID)
	if db.IsNotFound(err) {
		return "", gone
	}
	name := strings.TrimSpace(product.Brand + " " + product.Name)
	if variant.Name != "" {
		name += " · " + variant.Name
	}

	return name, err
}

// AddLine agrega quantity unidades a cost pesos cada una. Si el producto ya
// está en la compra, suma a su línea y deja el costo nuevo.
func AddLine(ctx context.Context, purchaseID, variantID, quantity, cost int64) (models.Purchase, error) {
	return edit(ctx, purchaseID, "Purchase line add", func(ctx context.Context, purchase *models.Purchase) error {
		for _, line := range purchase.Lines {
			if line.VariantID != variantID {
				continue
			}
			if line.Quantity+quantity > inventory.MaxQuantity {
				return web.Errorf(http.StatusUnprocessableEntity, "La cantidad es muy grande.")
			}

			return model.Update(ctx, &line, db.Values{"quantity": line.Quantity + quantity, "unit_cost": cost})
		}
		description, err := Describe(ctx, variantID)
		if err != nil {
			return err
		}

		return model.Create(ctx, &models.PurchaseLine{
			PurchaseID: purchaseID, VariantID: variantID, Description: description, Quantity: quantity, UnitCost: cost,
		})
	})
}

// SetLine deja la línea con quantity y cost.
func SetLine(ctx context.Context, line models.PurchaseLine, quantity, cost int64) (models.Purchase, error) {
	return edit(ctx, line.PurchaseID, "Purchase line update", func(ctx context.Context, _ *models.Purchase) error {
		return model.Update(ctx, &line, db.Values{"quantity": quantity, "unit_cost": cost})
	})
}

// RemoveLine quita la línea. Si sus existencias ya entraron, queda en cero
// y salen al cerrar.
func RemoveLine(ctx context.Context, line models.PurchaseLine) (models.Purchase, error) {
	return edit(ctx, line.PurchaseID, "Purchase line remove", func(ctx context.Context, _ *models.Purchase) error {
		if line.AppliedQuantity > 0 {
			return model.Update(ctx, &line, db.Values{"quantity": 0})
		}

		return model.Delete(ctx, &line)
	})
}

// SetHeader cambia los datos de la factura.
func SetHeader(ctx context.Context, id int64, values db.Values) (models.Purchase, error) {
	return edit(ctx, id, "Purchase update", func(ctx context.Context, purchase *models.Purchase) error {
		return model.Update(ctx, purchase, values)
	})
}

// Take pasa el ingreso abierto a userID.
func Take(ctx context.Context, id, userID int64) (models.Purchase, error) {
	purchase, err := edit(ctx, id, "Purchase take", func(ctx context.Context, purchase *models.Purchase) error {
		return model.Update(ctx, purchase, db.Values{"holder_id": userID})
	})
	if db.IsUniqueViolation(err) {
		err = errBusy
	}

	return purchase, err
}

// Close termina el ingreso: entran a la tienda las existencias que falten
// por aplicar y se actualizan los costos.
func Close(ctx context.Context, id int64) (models.Purchase, error) {
	return edit(ctx, id, "Purchase close", func(ctx context.Context, purchase *models.Purchase) error {
		if !slices.ContainsFunc(purchase.Lines, func(l models.PurchaseLine) bool { return l.Quantity > 0 }) {
			return web.Errorf(http.StatusUnprocessableEntity, "Agrega al menos un producto.")
		}
		values := db.Values{"status": models.PurchaseClosed}
		if purchase.ReceivedAt == nil {
			values["received_at"] = date.Now(ctx)
		}
		if err := model.Update(ctx, purchase, values); err != nil {
			return err
		}
		// Siempre en el mismo orden, para que dos cierres no se bloqueen.
		lines := slices.SortedFunc(slices.Values(purchase.Lines), func(a, b models.PurchaseLine) int {
			return int(a.VariantID - b.VariantID)
		})
		for _, line := range lines {
			if err := apply(ctx, purchase, &line); err != nil {
				return err
			}
		}

		return nil
	})
}

// apply lleva al inventario la diferencia entre line y lo que ya entró.
func apply(ctx context.Context, purchase *models.Purchase, line *models.PurchaseLine) error {
	if line.Quantity == line.AppliedQuantity && line.UnitCost == line.AppliedCost {
		return nil
	}
	variant, err := inventory.Lock(ctx, line.VariantID)
	if db.IsNotFound(err) {
		return web.Errorf(http.StatusConflict, "«%s» está en la papelera: recupéralo o quítalo de la compra.", line.Description)
	}
	if err != nil {
		return err
	}
	if _, err := Describe(ctx, line.VariantID); err != nil {
		return err
	}

	quantity := line.Quantity - line.AppliedQuantity
	value := line.Quantity*line.UnitCost - line.AppliedQuantity*line.AppliedCost
	average := inventory.AverageCost(&variant, quantity, value, line.UnitCost)
	if inventory.Stock(&variant, models.StockStore)+quantity < 0 {
		return web.Errorf(http.StatusConflict, "De «%s» solo quedan %d en la tienda: no se pueden quitar %d.",
			line.Description, variant.StockStore, -quantity)
	}
	err = inventory.Move(ctx, &variant, models.StockMovement{
		Location: models.StockStore, Kind: models.StockPurchase, Quantity: quantity, UnitCost: line.UnitCost, PurchaseID: &purchase.ID,
	})
	if err != nil {
		return err
	}
	if line.Quantity == 0 {
		err = model.Delete(ctx, line)
	} else {
		err = model.Update(ctx, line, db.Values{"applied_quantity": line.Quantity, "applied_cost": line.UnitCost})
	}
	if err != nil {
		return err
	}
	last, err := lastCost(ctx, variant.ID)
	if err != nil {
		return err
	}

	return model.Update(ctx, &variant, db.Values{"average_cost": average, "last_cost": last})
}

// lastCost es a cómo se compró la variante la última vez; 0 = nunca.
// Corregir una factura vieja no cambia el de una más nueva.
func lastCost(ctx context.Context, variantID int64) (int64, error) {
	costs, err := db.Select[int64](ctx, `select l.applied_cost from purchase_lines l
		join purchases p on p.id = l.purchase_id
		where l.variant_id = ? and l.applied_quantity > 0
		order by p.received_at desc, p.id desc limit 1`, variantID)
	if err != nil || len(costs) == 0 {
		return 0, err
	}

	return costs[0], nil
}

// Reopen abre otra vez una compra cerrada, a nombre de userID.
func Reopen(ctx context.Context, id, userID int64) (models.Purchase, error) {
	var purchase models.Purchase
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if purchase, err = Purchases().LockForUpdate().Find(ctx, id); err != nil {
			return err
		}
		if purchase.Status == models.PurchaseOpen {
			return web.Errorf(http.StatusConflict, "Esta compra ya está abierta.")
		}
		if err := model.Update(ctx, &purchase, db.Values{"status": models.PurchaseOpen, "holder_id": userID}); err != nil {
			return err
		}

		return history.Record(ctx, models.ActionUpdate, &purchase, "Purchase reopen")
	})
	if db.IsUniqueViolation(err) {
		err = errBusy
	}

	return purchase, err
}

// Discard manda a la papelera un ingreso que nunca se cerró.
func Discard(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		purchase, err := Purchases().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if purchase.ReceivedAt != nil {
			return web.Errorf(http.StatusConflict, "Esta compra ya entró al inventario: no se puede descartar.")
		}

		return trash.Send(ctx, &purchase, "Purchase discard")
	})
}
