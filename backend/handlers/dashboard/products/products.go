// Package products son los productos de la tienda en el dashboard: crear,
// editar con sus variantes y mandar a la papelera. Las fotos y publicar son
// otros recursos (productimages, productpublications).
package products

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
	"app/policies"
	"app/store"
)

type Product struct {
	Name             string      `json:"name"`
	Brand            string      `json:"brand"`
	Category         string      `json:"category"`
	Description      string      `json:"description"`
	ForSale          bool        `json:"for_sale"`
	InternalUse      bool        `json:"internal_use"`
	ExpectedServices int         `json:"expected_services"`
	ServiceIDs       []models.ID `json:"service_ids"`
	TaxRate          int         `json:"tax_rate"`
	Variants         []Variant   `json:"variants"`
}

func (f *Product) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(120)),
		rule.Field(&f.Brand, rule.Max(60)),
		rule.Field(&f.Category, rule.Required, rule.Max(40)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.ExpectedServices, rule.Between(0, 10_000).Message("El rendimiento no es válido.")),
		rule.Field(&f.ServiceIDs, rule.Max(300)),
		rule.Field(&f.TaxRate, rule.In(models.TaxRates...).Message("El IVA es 0, 5 o 19 %.")),
		rule.Field(&f.Variants, rule.Required, rule.Max(100)),
	)
}

// Variant es una variante del formulario; sin id es nueva.
type Variant struct {
	ID      *models.ID `json:"id"`
	Name    string     `json:"name"`
	Barcode string     `json:"barcode"`
	Price   int64      `json:"price"`
}

func (v *Variant) Rules() validation.Rules {
	return validation.For(v,
		rule.Field(&v.Name, rule.Max(60)),
		rule.Field(&v.Barcode, rule.Regex(`^[A-Za-z0-9\- ]{4,32}$`).Message("Son de 4 a 32 letras, números o guiones.")),
		rule.Field(&v.Price, rule.Between(0, catalog.MaxPrice).Message("El precio no es válido.")),
	)
}

// Index son todos los productos por nombre, también los borradores.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyProduct()); err != nil {
		return web.Fail(err)
	}
	all, err := store.Products().OrderByRaw("lower(name), id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views := []store.View{}
	for _, product := range all {
		views = append(views, store.NewView(product))
	}

	return web.JSON(views)
}

// Store crea el producto como borrador. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateProduct()); err != nil {
		return web.Fail(err)
	}

	return save(r, 0, web.Created)
}

// Update guarda el producto y sus variantes: las que no vengan van a la
// papelera. Dejar de venderlo lo quita de la tienda.
func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateProduct(&product)); err != nil {
		return web.Fail(err)
	}

	return save(r, product.ID, web.JSON)
}

// Destroy manda el producto a la papelera. Responde 204.
func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteProduct(&product)); err != nil {
		return web.Fail(err)
	}
	if err := store.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func save(r *web.Request, id int64, respond func(any) *web.Response) *web.Response {
	form, err := r.Validate[Product]()
	if err != nil {
		return web.Fail(err)
	}
	if !form.ForSale && !form.InternalUse {
		return web.Invalid("for_sale", "Elige si es para vender, de uso interno o ambos.")
	}
	variants := make([]store.Variant, len(form.Variants))
	for i, v := range form.Variants {
		variants[i] = store.Variant{
			Name: catalog.Squish(v.Name), Barcode: store.NormalizeBarcode(v.Barcode), Price: v.Price,
		}
		if v.ID != nil {
			variants[i].ID = *v.ID
		}
	}
	product, err := store.Save(r, models.Product{
		ID: id, Name: catalog.Squish(form.Name), Brand: catalog.Squish(form.Brand), Category: catalog.Squish(form.Category),
		Description: strings.TrimSpace(form.Description), ForSale: form.ForSale, InternalUse: form.InternalUse,
		ExpectedServices: form.ExpectedServices, ServiceIDs: db.NewJSON(append([]models.ID{}, form.ServiceIDs...)),
		TaxRate: form.TaxRate,
	}, variants)
	if err != nil {
		return web.Fail(err)
	}

	return respond(store.NewView(product))
}
