// Package purchases es el ingreso de facturas de compra. Cada persona tiene
// uno abierto a la vez; sus productos son otro recurso (purchaselines) y
// terminarlo también (purchaseclosures).
package purchases

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/history"
	"app/models"
	"app/policies"
	"app/purchasing"
)

// Purchase son los datos de la factura.
type Purchase struct {
	SupplierID      models.ID  `json:"supplier_id"`
	PurchaseOrderID *models.ID `json:"purchase_order_id"`
	InvoiceNumber   string     `json:"invoice_number"`
	InvoiceDate     *date.Date `json:"invoice_date"`
	InvoiceTotal    *int64     `json:"invoice_total"`
	Note            string     `json:"note"`
}

func (f *Purchase) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SupplierID, rule.Required),
		rule.Field(&f.InvoiceNumber, rule.Required, rule.Max(40)),
		rule.Field(&f.InvoiceTotal, rule.Between(0, 1_000_000_000)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

// Index son las últimas 200 compras, las abiertas primero. Sin permiso para
// verlas todas, solo las propias.
func Index(r *web.Request) *web.Response {
	all, err := auth.Can(r, policies.ViewAnyPurchase())
	if err != nil {
		return web.Fail(err)
	}
	query := purchasing.Purchases()
	if !all {
		if err := auth.Authorize(r, policies.CreatePurchase()); err != nil {
			return web.Fail(err)
		}
		query = query.WhereEq("holder_id", models.CurrentUser(r).ID)
	}
	purchases, err := query.OrderByRaw("status = 'open' desc, id desc").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := purchasing.Views(r, purchases...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views)
}

// Store abre un ingreso a nombre de quien lo crea. 409 si ya tiene uno.
// Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreatePurchase()); err != nil {
		return web.Fail(err)
	}
	values, err := input(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	busy, err := model.Query[models.Purchase]().WhereEq("holder_id", user.ID).WhereEq("status", models.PurchaseOpen).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if busy {
		return web.Fail(web.Errorf(http.StatusConflict, "Ya tienes un ingreso abierto: termínalo antes de empezar otro."))
	}
	values.HolderID, values.CreatedBy, values.Status = user.ID, &user.ID, models.PurchaseOpen
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &values); err != nil {
			return err
		}

		return history.Record(ctx, models.ActionCreate, &values, "Purchase create")
	})
	if err != nil {
		return web.Fail(duplicate(err))
	}

	return Respond(r, values, nil, web.Created)
}

func Show(r *web.Request) *web.Response {
	purchase, err := purchasing.Purchases().FromRoute(r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewPurchase(&purchase)); err != nil {
		return web.Fail(err)
	}

	return Respond(r, purchase, nil, web.JSON)
}

// Update cambia los datos de la factura.
func Update(r *web.Request) *web.Response {
	purchase, err := model.FromRoute[models.Purchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.EditPurchase(&purchase)); err != nil {
		return web.Fail(err)
	}
	values, err := input(r)
	if err != nil {
		return web.Fail(err)
	}
	purchase, err = purchasing.SetHeader(r, purchase.ID, db.Values{
		"supplier_id": values.SupplierID, "supplier_name": values.SupplierName, "purchase_order_id": values.PurchaseOrderID,
		"invoice_number": values.InvoiceNumber, "invoice_date": values.InvoiceDate, "invoice_total": values.InvoiceTotal,
		"note": values.Note,
	})

	return Respond(r, purchase, duplicate(err), web.JSON)
}

// Destroy descarta un ingreso que no se ha cerrado: va a la papelera.
// Responde 204.
func Destroy(r *web.Request) *web.Response {
	purchase, err := model.FromRoute[models.Purchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DiscardPurchase(&purchase)); err != nil {
		return web.Fail(err)
	}
	if err := purchasing.Discard(r, purchase.ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Respond responde la vista de purchase, o err.
func Respond(r *web.Request, purchase models.Purchase, err error, with func(any) *web.Response) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	views, err := purchasing.Views(r, purchase)
	if err != nil {
		return web.Fail(err)
	}

	return with(views[0])
}

// input son los datos del formulario, con un proveedor y una orden que
// existen y van juntos.
func input(r *web.Request) (models.Purchase, error) {
	form, err := r.Validate[Purchase]()
	if err != nil {
		return models.Purchase{}, err
	}
	supplier, ok, err := purchasing.SupplierOf(r, int64(form.SupplierID))
	if err != nil {
		return models.Purchase{}, err
	}
	if !ok {
		return models.Purchase{}, invalid("supplier_id", "Este proveedor ya no existe.")
	}
	purchase := models.Purchase{
		SupplierID: supplier.ID, SupplierName: supplier.Name, InvoiceNumber: purchasing.NormalizeInvoice(form.InvoiceNumber),
		InvoiceDate: form.InvoiceDate, InvoiceTotal: form.InvoiceTotal, Note: strings.TrimSpace(form.Note),
	}
	if form.PurchaseOrderID != nil {
		order, err := model.Find[models.PurchaseOrder](r, int64(*form.PurchaseOrderID))
		if db.IsNotFound(err) || (err == nil && order.SupplierID != supplier.ID) {
			return purchase, invalid("purchase_order_id", "Esta orden no es de este proveedor.")
		}
		if err != nil {
			return purchase, err
		}
		purchase.PurchaseOrderID = &order.ID
	}

	return purchase, nil
}

// duplicate explica el error de ingresar la misma factura otra vez.
func duplicate(err error) error {
	if db.IsUniqueViolation(err) {
		return invalid("invoice_number", "Esta factura del proveedor ya se ingresó.")
	}

	return err
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
