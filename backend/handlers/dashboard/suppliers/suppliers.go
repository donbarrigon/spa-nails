// Package suppliers son los proveedores de la tienda.
package suppliers

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
	"app/trash"
)

type Supplier struct {
	Name  string `json:"name"`
	TaxID string `json:"tax_id"`
	Phone string `json:"phone"`
	Email string `json:"email"`
	Note  string `json:"note"`
}

func (f *Supplier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(120)),
		rule.Field(&f.TaxID, rule.Max(30)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Email, rule.Email, rule.Max(120)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

// Index son los proveedores por nombre.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnySupplier()); err != nil {
		return web.Fail(err)
	}
	all, err := model.Query[models.Supplier]().OrderByRaw("lower(name), id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(all)
}

// Store crea un proveedor. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateSupplier()); err != nil {
		return web.Fail(err)
	}
	supplier := models.Supplier{}
	if response := fill(r, &supplier); response != nil {
		return response
	}
	if err := model.Create(r, &supplier); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionCreate, &supplier, "Supplier create"); err != nil {
		return web.Fail(err)
	}

	return web.Created(supplier)
}

func Update(r *web.Request) *web.Response {
	supplier, err := model.FromRoute[models.Supplier](r, "supplier")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateSupplier(&supplier)); err != nil {
		return web.Fail(err)
	}
	if response := fill(r, &supplier); response != nil {
		return response
	}
	if err := model.Save(r, &supplier); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &supplier, "Supplier update"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(supplier)
}

// Destroy manda el proveedor a la papelera; sus compras conservan su nombre.
// Responde 204.
func Destroy(r *web.Request) *web.Response {
	supplier, err := model.FromRoute[models.Supplier](r, "supplier")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteSupplier(&supplier)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, &supplier, "Supplier delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// fill pasa el formulario a supplier; el nombre no se repite.
func fill(r *web.Request, supplier *models.Supplier) *web.Response {
	form, err := r.Validate[Supplier]()
	if err != nil {
		return web.Fail(err)
	}
	name := catalog.Squish(form.Name)
	taken, err := model.Query[models.Supplier]().WhereRaw("lower(name) = lower(?)", name).WhereNe("id", supplier.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "Ya hay un proveedor con este nombre.")
	}
	supplier.Name, supplier.TaxID, supplier.Phone = name, catalog.Squish(form.TaxID), catalog.Squish(form.Phone)
	supplier.Email, supplier.Note = strings.TrimSpace(form.Email), strings.TrimSpace(form.Note)

	return nil
}
