// Package supply es lo que gasta el spa: los pedidos internos a la tienda y
// los envases que se empiezan y se terminan. No es una venta: lo entregado
// queda como gasto, al costo.
package supply

import (
	"context"
	"fmt"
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
	"app/notify"
	"app/purchasing"
	"app/trash"
)

// Link es la pantalla de insumos: la abren los avisos.
const Link = "/supplies"

var errDelivered = web.Errorf(http.StatusConflict, "Este pedido ya se entregó.")

// Quantity es cuánto de una variante: lo pedido, lo aprobado o lo devuelto.
type Quantity struct {
	VariantID models.ID
	Quantity  int64
}

// Request crea un pedido de requester y avisa a los encargados. Solo se
// piden productos de uso interno.
func Request(ctx context.Context, requester *models.User, note string, wanted []Quantity) (models.InternalOrder, error) {
	order := models.InternalOrder{
		RequestedBy: requester.ID, RequesterName: requester.Name, Note: note, Status: models.OrderRequested,
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		lines := []models.InternalLine{}
		for _, w := range wanted {
			description, err := purchasing.Describe(ctx, int64(w.VariantID))
			if err != nil {
				return err
			}
			internal, err := isInternal(ctx, int64(w.VariantID))
			if err != nil {
				return err
			}
			if !internal {
				return web.Errorf(http.StatusUnprocessableEntity, "«%s» no es de uso interno.", description)
			}
			lines = append(lines, models.InternalLine{VariantID: w.VariantID, Description: description, Requested: w.Quantity})
		}
		order.Lines = db.NewJSON(lines)
		if err := model.Create(ctx, &order); err != nil {
			return err
		}
		if err := history.Record(ctx, models.ActionCreate, &order, "Internal order create"); err != nil {
			return err
		}
		managers, err := managers(ctx)
		if err != nil {
			return err
		}

		return tell(ctx, &order, "internal_order.requested", "Nuevo pedido interno",
			requester.Name+" pidió "+summary(lines, func(l models.InternalLine) int64 { return l.Requested }), managers...)
	})

	return order, err
}

// Decide aprueba el pedido con las cantidades de approved (lo que no venga
// queda en cero) o, sin ninguna, lo rechaza. Se puede cambiar hasta que se
// entregue.
func Decide(ctx context.Context, id int64, approved []Quantity, note string) (models.InternalOrder, error) {
	return edit(ctx, id, "Internal order decide", func(ctx context.Context, order *models.InternalOrder) error {
		if order.Status == models.OrderDelivered {
			return errDelivered
		}
		status := models.OrderRejected
		lines := slices.Clone(order.Lines.V)
		for i := range lines {
			lines[i].Quantity = 0
		}
		for _, a := range approved {
			i := slices.IndexFunc(lines, func(l models.InternalLine) bool { return l.VariantID == a.VariantID })
			if i < 0 {
				return errNotInOrder()
			}
			lines[i].Quantity = a.Quantity
			if a.Quantity > 0 {
				status = models.OrderApproved
			}
		}
		err := model.Update(ctx, order, db.Values{
			"lines": db.NewJSON(lines), "status": status, "decision_note": note,
			"decided_by": history.Actor(ctx), "decided_at": date.Now(ctx),
		})
		if err != nil {
			return err
		}
		title, body := "Rechazaron tu pedido", note
		if status == models.OrderApproved {
			title = "Aprobaron tu pedido"
			body = strings.TrimSpace(summary(lines, func(l models.InternalLine) int64 { return l.Quantity }) + ". " + note)
		}

		return tell(ctx, order, "internal_order.decided", title, body, order.RequestedBy)
	})
}

// Deliver pasa lo aprobado de la tienda al spa y congela su costo: ese es
// el gasto.
func Deliver(ctx context.Context, id int64) (models.InternalOrder, error) {
	return edit(ctx, id, "Internal order deliver", func(ctx context.Context, order *models.InternalOrder) error {
		switch order.Status {
		case models.OrderDelivered:
			return errDelivered
		case models.OrderApproved:
		default:
			return web.Errorf(http.StatusConflict, "Primero hay que aprobar el pedido.")
		}
		lines := slices.Clone(order.Lines.V)
		for _, i := range lockOrder(lines) {
			line := &lines[i]
			if line.Quantity == 0 {
				continue
			}
			variant, err := lock(ctx, line.VariantID, line.Description)
			if err != nil {
				return err
			}
			if variant.StockStore < line.Quantity {
				return web.Errorf(http.StatusConflict, "De «%s» solo hay %d en la tienda: cambia la cantidad aprobada.",
					line.Description, variant.StockStore)
			}
			line.UnitCost = variant.AverageCost
			if err := transfer(ctx, &variant, order, models.StockInternalOrder, line.Quantity, line.UnitCost); err != nil {
				return err
			}
		}
		err := model.Update(ctx, order, db.Values{
			"lines": db.NewJSON(lines), "status": models.OrderDelivered,
			"delivered_by": history.Actor(ctx), "delivered_at": date.Now(ctx),
		})
		if err != nil {
			return err
		}

		return tell(ctx, order, "internal_order.delivered", "Entregaron tu pedido",
			summary(lines, func(l models.InternalLine) int64 { return l.Quantity }), order.RequestedBy)
	})
}

// Return devuelve a la tienda lo que no se abrió, y lo descuenta del gasto.
func Return(ctx context.Context, id int64, returned []Quantity) (models.InternalOrder, error) {
	return edit(ctx, id, "Internal order return", func(ctx context.Context, order *models.InternalOrder) error {
		if order.Status != models.OrderDelivered {
			return web.Errorf(http.StatusConflict, "Este pedido todavía no se ha entregado.")
		}
		lines := slices.Clone(order.Lines.V)
		byVariant := map[models.ID]int64{}
		for _, r := range returned {
			if !slices.ContainsFunc(lines, func(l models.InternalLine) bool { return l.VariantID == r.VariantID }) {
				return errNotInOrder()
			}
			byVariant[r.VariantID] += r.Quantity
		}
		for _, i := range lockOrder(lines) {
			line := &lines[i]
			quantity := byVariant[line.VariantID]
			if quantity == 0 {
				continue
			}
			if left := line.Quantity - line.Returned; quantity > left {
				return web.Errorf(http.StatusConflict, "De «%s» solo se pueden devolver %d de este pedido.", line.Description, left)
			}
			variant, err := lock(ctx, line.VariantID, line.Description)
			if err != nil {
				return err
			}
			unopened, err := unopened(ctx, &variant)
			if err != nil {
				return err
			}
			if quantity > unopened {
				return web.Errorf(http.StatusConflict, "De «%s» solo quedan %d sin abrir en el spa.", line.Description, unopened)
			}
			line.Returned += quantity
			if err := transfer(ctx, &variant, order, models.StockInternalReturn, -quantity, line.UnitCost); err != nil {
				return err
			}
		}

		return model.Update(ctx, order, db.Values{"lines": db.NewJSON(lines)})
	})
}

// Cancel manda a la papelera un pedido que no se ha entregado.
func Cancel(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		order, err := model.Query[models.InternalOrder]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if order.Status == models.OrderDelivered {
			return errDelivered
		}

		return trash.Send(ctx, &order, "Internal order delete")
	})
}

// edit corre change con el pedido bloqueado y lo registra como queda.
func edit(ctx context.Context, id int64, description string, change func(context.Context, *models.InternalOrder) error) (models.InternalOrder, error) {
	var order models.InternalOrder
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if order, err = model.Query[models.InternalOrder]().LockForUpdate().Find(ctx, id); err != nil {
			return err
		}
		if err := change(ctx, &order); err != nil {
			return err
		}
		if order, err = model.Find[models.InternalOrder](ctx, id); err != nil {
			return err
		}

		return history.Record(ctx, models.ActionUpdate, &order, description)
	})

	return order, err
}

// transfer pasa quantity de la tienda al spa; negativa, del spa a la tienda.
func transfer(ctx context.Context, variant *models.ProductVariant, order *models.InternalOrder, kind models.StockKind, quantity, cost int64) error {
	for _, move := range []models.StockMovement{
		{Location: models.StockStore, Quantity: -quantity},
		{Location: models.StockSpa, Quantity: quantity},
	} {
		move.Kind, move.UnitCost, move.InternalOrderID = kind, cost, &order.ID
		if err := inventory.Move(ctx, variant, move); err != nil {
			return err
		}
	}

	return nil
}

// lockOrder son los índices de lines por variante: siempre se bloquean en
// el mismo orden, para que dos entregas no se traben.
func lockOrder(lines []models.InternalLine) []int {
	order := make([]int, len(lines))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return int(lines[a].VariantID - lines[b].VariantID) })

	return order
}

func lock(ctx context.Context, variantID models.ID, description string) (models.ProductVariant, error) {
	variant, err := inventory.Lock(ctx, int64(variantID))
	if db.IsNotFound(err) {
		return variant, web.Errorf(http.StatusConflict, "«%s» está en la papelera.", description)
	}

	return variant, err
}

// unopened es cuánto hay de variant en el spa sin abrir.
func unopened(ctx context.Context, variant *models.ProductVariant) (int64, error) {
	open, err := model.Query[models.Container]().WhereEq("variant_id", variant.ID).WhereNull("finished_at").Count(ctx)

	return max(variant.StockSpa-int64(open), 0), err
}

func isInternal(ctx context.Context, variantID int64) (bool, error) {
	variant, err := model.Find[models.ProductVariant](ctx, variantID)
	if err != nil {
		return false, err
	}
	product, err := model.Find[models.Product](ctx, variant.ProductID)

	return product.InternalUse, err
}

func errNotInOrder() error {
	return web.Errorf(http.StatusUnprocessableEntity, "Ese producto no está en el pedido.")
}

// managers son quienes aprueban los pedidos.
func managers(ctx context.Context) ([]int64, error) {
	return db.Table("users").
		WhereRaw("jsonb_exists(permissions, ?) or jsonb_exists(permissions, ?) or jsonb_exists(roles, ?)",
			"internal_orders.update", models.AllPermissions, models.RoleAdmin).
		Pluck[int64](ctx, "id")
}

// tell avisa a to, menos a quien hizo el cambio.
func tell(ctx context.Context, order *models.InternalOrder, kind, title, body string, to ...int64) error {
	if actor := history.Actor(ctx); actor != nil {
		to = slices.DeleteFunc(to, func(id int64) bool { return id == *actor })
	}

	return notify.Users(ctx, notify.Notice{
		Kind: kind, Title: title, Body: body, Link: Link, Tag: fmt.Sprintf("internal-order-%d", order.ID),
	}, to...)
}

// summary es "2 × Acetona, 1 × Limas y 3 más", sin las líneas en cero.
func summary(lines []models.InternalLine, quantity func(models.InternalLine) int64) string {
	const shown = 3
	parts := []string{}
	for _, line := range lines {
		if n := quantity(line); n > 0 {
			parts = append(parts, fmt.Sprintf("%d × %s", n, line.Description))
		}
	}
	if len(parts) > shown {
		return fmt.Sprintf("%s y %d más", strings.Join(parts[:shown], ", "), len(parts)-shown)
	}

	return strings.Join(parts, ", ")
}
