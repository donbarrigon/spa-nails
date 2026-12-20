// Package purchaseorders son las órdenes de compra: lo que se le pide a un
// proveedor. Lo que va llegando sale de las compras que la mencionan.
package purchaseorders

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/history"
	"app/inventory"
	"app/models"
	"app/policies"
	"app/purchasing"
	"app/trash"
)

type Order struct {
	SupplierID models.ID `json:"supplier_id"`
	Note       string    `json:"note"`
	Lines      []Line    `json:"lines"`
}

func (f *Order) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SupplierID, rule.Required),
		rule.Field(&f.Note, rule.Max(1000)),
		rule.Field(&f.Lines, rule.Required, rule.Max(300)),
	)
}

type Line struct {
	VariantID models.ID `json:"variant_id"`
	Quantity  int64     `json:"quantity"`
}

func (l *Line) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.VariantID, rule.Required),
		rule.Field(&l.Quantity, rule.Between(1, inventory.MaxQuantity).Message("Escribe la cantidad.")),
	)
}

// Index son las últimas 200 órdenes, las más nuevas primero.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyPurchaseOrder()); err != nil {
		return web.Fail(err)
	}
	orders, err := model.Query[models.PurchaseOrder]().OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := purchasing.OrderViews(r, orders...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views)
}

// Store crea una orden. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreatePurchaseOrder()); err != nil {
		return web.Fail(err)
	}
	order := models.PurchaseOrder{CreatedBy: history.Actor(r)}
	if err := fill(r, &order); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &order); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionCreate, &order, "Purchase order create"); err != nil {
		return web.Fail(err)
	}

	return respond(r, order, web.Created)
}

func Update(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.PurchaseOrder](r, "purchase_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdatePurchaseOrder(&order)); err != nil {
		return web.Fail(err)
	}
	if order.ClosedAt != nil {
		return web.Fail(web.Errorf(http.StatusConflict, "Esta orden está cerrada."))
	}
	if err := fill(r, &order); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &order); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &order, "Purchase order update"); err != nil {
		return web.Fail(err)
	}

	return respond(r, order, web.JSON)
}

// Destroy manda la orden a la papelera; las compras que la mencionan se
// quedan. Responde 204.
func Destroy(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.PurchaseOrder](r, "purchase_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeletePurchaseOrder(&order)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, &order, "Purchase order delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func fill(r *web.Request, order *models.PurchaseOrder) error {
	form, err := r.Validate[Order]()
	if err != nil {
		return err
	}
	var fields validation.Errors
	supplier, ok, err := purchasing.SupplierOf(r, int64(form.SupplierID))
	if err != nil {
		return err
	}
	if !ok {
		fields.Add("supplier_id", "Este proveedor ya no existe.")
	}
	known := map[models.ID]string{}
	for _, line := range order.Lines.V {
		known[line.VariantID] = line.Description
	}
	lines, seen := []models.OrderLine{}, map[models.ID]bool{}
	for i, line := range form.Lines {
		if seen[line.VariantID] {
			fields.Add(fmt.Sprintf("lines.%d.variant_id", i), "Este producto está repetido.")
			continue
		}
		seen[line.VariantID] = true
		description, ok := known[line.VariantID]
		if !ok {
			if description, err = purchasing.Describe(r, int64(line.VariantID)); err != nil {
				return err
			}
		}
		lines = append(lines, models.OrderLine{VariantID: line.VariantID, Description: description, Quantity: line.Quantity})
	}
	if len(fields) > 0 {
		return &web.InputError{Fields: fields}
	}
	order.SupplierID, order.SupplierName = supplier.ID, supplier.Name
	order.Lines, order.Note = db.NewJSON(lines), strings.TrimSpace(form.Note)

	return nil
}

func respond(r *web.Request, order models.PurchaseOrder, with func(any) *web.Response) *web.Response {
	views, err := purchasing.OrderViews(r, order)
	if err != nil {
		return web.Fail(err)
	}

	return with(views[0])
}
