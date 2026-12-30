// Package store son los productos de la tienda: guardar uno con sus
// variantes, su galería y cómo los lee el dashboard.
package store

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/history"
	"app/models"
	"app/trash"
)

// MaxImages es cuántas fotos caben en la galería de un producto.
const MaxImages = 20

// Products son los productos con sus variantes en orden.
func Products() *model.Builder[models.Product] {
	return model.Query[models.Product]().
		WithQuery("variants", func(q *model.Builder[models.ProductVariant]) *model.Builder[models.ProductVariant] {
			return q.OrderBy("position").OrderBy("id")
		})
}

// Lock es el producto bloqueado hasta el commit, con sus variantes.
func Lock(ctx context.Context, id int64) (models.Product, error) {
	return Products().LockForUpdate().Find(ctx, id)
}

// Variant es una variante como llega del formulario; ID 0 = nueva.
type Variant struct {
	ID      models.ID
	Name    string
	Barcode string
	Price   int64
}

// Save crea (ID 0) o guarda product y deja sus variantes como variants, en
// ese orden: las que falten van a la papelera. La marca y la categoría se
// escriben como en los productos que ya las usan, para no duplicarlas.
func Save(ctx context.Context, product models.Product, variants []Variant) (models.Product, error) {
	var saved models.Product
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if product.Brand, err = canonical(ctx, "brand", product.Brand); err != nil {
			return err
		}
		if product.Category, err = canonical(ctx, "category", product.Category); err != nil {
			return err
		}

		action, description := models.ActionUpdate, "Product update"
		var current []models.ProductVariant
		if product.ID == 0 {
			action, description = models.ActionCreate, "Product create"
			product.Images = db.NewJSON([]models.ProductImage{})
			if err := model.Create(ctx, &product); err != nil {
				return err
			}
		} else {
			stored, err := Lock(ctx, product.ID)
			if err != nil {
				return err
			}
			current = stored.Variants
			if !product.ForSale {
				stored.PublishedAt = nil
			}
			stored.Name, stored.Brand, stored.Category = product.Name, product.Brand, product.Category
			stored.Description = product.Description
			stored.ForSale, stored.InternalUse = product.ForSale, product.InternalUse
			stored.ExpectedServices, stored.ServiceIDs = product.ExpectedServices, product.ServiceIDs
			stored.TaxRate = product.TaxRate
			product = stored
		}
		if err := check(ctx, &product, current, variants); err != nil {
			return err
		}
		if err := removeMissing(ctx, &product, current, variants); err != nil {
			return err
		}
		if err := model.Save(ctx, &product); err != nil {
			return err
		}
		if err := saveVariants(ctx, &product, current, variants); err != nil {
			return err
		}
		if saved, err = Products().Find(ctx, product.ID); err != nil {
			return err
		}

		return history.Record(ctx, action, &saved, description)
	})
	if db.IsUniqueViolation(err) {
		return saved, invalid("variants", "Otro producto acaba de usar uno de estos códigos de barras.")
	}

	return saved, err
}

// removeMissing manda a la papelera las variantes de current que no están en
// variants; sus fotos quedan en la galería, sin variante.
func removeMissing(ctx context.Context, product *models.Product, current []models.ProductVariant, variants []Variant) error {
	for _, old := range current {
		if slices.ContainsFunc(variants, func(v Variant) bool { return int64(v.ID) == old.ID }) {
			continue
		}
		if err := ensureEmpty(ctx, old.ProductID, old.ID); err != nil {
			return err
		}
		if err := trash.Send(ctx, &old, "Product variant delete"); err != nil {
			return err
		}
		for i, image := range product.Images.V {
			if image.VariantID != nil && int64(*image.VariantID) == old.ID {
				product.Images.V[i].VariantID = nil
			}
		}
	}

	return nil
}

// Delete manda el producto a la papelera, si no quedan existencias.
func Delete(ctx context.Context, product *models.Product) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := ensureEmpty(ctx, product.ID, 0); err != nil {
			return err
		}

		return trash.Send(ctx, product, "Product delete")
	})
}

// ensureEmpty pide que no queden existencias de la variante variantID, o de
// ninguna del producto si es 0. Las bloquea: mientras tanto no entra nada.
func ensureEmpty(ctx context.Context, productID, variantID int64) error {
	query := model.Query[models.ProductVariant]().WhereEq("product_id", productID).LockForUpdate()
	if variantID != 0 {
		query = query.WhereEq("id", variantID)
	}
	variants, err := query.Get(ctx)
	if err != nil {
		return err
	}
	for _, v := range variants {
		if stock := v.StockStore + v.StockSpa; stock > 0 {
			return web.Errorf(http.StatusConflict, "Todavía hay %d en existencia: ajusta el inventario a cero primero.", stock)
		}
	}

	return nil
}

func saveVariants(ctx context.Context, product *models.Product, current []models.ProductVariant, variants []Variant) error {
	// Los códigos se sueltan antes de asignarlos: dos variantes pueden
	// intercambiar el suyo.
	_, err := db.Exec(ctx, "update product_variants set barcode = null where product_id = ?", product.ID)
	if err != nil {
		return err
	}
	for i, v := range variants {
		variant := models.ProductVariant{ProductID: product.ID}
		for _, old := range current {
			if old.ID == int64(v.ID) {
				variant = old
			}
		}
		variant.Name, variant.Price, variant.Position, variant.Barcode = v.Name, v.Price, i, nil
		if v.Barcode != "" {
			variant.Barcode = &v.Barcode
		}
		if variant.ID == 0 {
			err = model.Create(ctx, &variant)
		} else {
			_, err = db.Exec(ctx, "update product_variants set name = ?, price = ?, position = ?, barcode = ?, updated_at = now() where id = ?",
				variant.Name, variant.Price, variant.Position, variant.Barcode, variant.ID)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// check revisa las variantes: que sean del producto, sin nombres ni códigos
// repetidos, sin códigos de otro producto y con precio si está publicado.
func check(ctx context.Context, product *models.Product, current []models.ProductVariant, variants []Variant) error {
	var fields validation.Errors
	names, barcodes := map[string]bool{}, map[string]bool{}
	for i, v := range variants {
		at := fmt.Sprintf("variants.%d.", i)
		if v.ID != 0 && !slices.ContainsFunc(current, func(old models.ProductVariant) bool { return old.ID == int64(v.ID) }) {
			fields.Add(at+"name", "Esta variante ya no existe: vuelve a abrir el producto.")
		}
		if len(variants) > 1 && v.Name == "" {
			fields.Add(at+"name", "Escribe el tono, tamaño o presentación.")
		}
		if name := strings.ToLower(v.Name); name != "" {
			if names[name] {
				fields.Add(at+"name", "Esta variante está repetida.")
			}
			names[name] = true
		}
		if product.PublishedAt != nil && v.Price == 0 {
			fields.Add(at+"price", "El producto está publicado: ponle precio.")
		}
		if v.Barcode == "" {
			continue
		}
		if barcodes[v.Barcode] {
			fields.Add(at+"barcode", "Este código está repetido.")
		}
		barcodes[v.Barcode] = true
		owner, err := barcodeOwner(ctx, v.Barcode, product.ID)
		if err != nil {
			return err
		}
		if owner != "" {
			fields.Add(at+"barcode", owner)
		}
	}
	if len(fields) > 0 {
		return &web.InputError{Fields: fields}
	}

	return nil
}

// barcodeOwner dice qué otro producto usa barcode; vacío = está libre.
func barcodeOwner(ctx context.Context, barcode string, productID int64) (string, error) {
	variant, err := model.Query[models.ProductVariant]().WhereEq("barcode", barcode).WhereNe("product_id", productID).First(ctx)
	if db.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	product, err := model.Find[models.Product](ctx, variant.ProductID)
	if db.IsNotFound(err) {
		return "Este código es de un producto que está en la papelera.", nil
	}

	return fmt.Sprintf("Este código ya es de «%s».", product.Name), err
}

// canonical es value escrito como en el primer producto que ya lo usa, sin
// distinguir mayúsculas; column es brand o category.
func canonical(ctx context.Context, column, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	used, err := model.Query[models.Product]().WhereRaw("lower("+column+") = lower(?)", value).OrderBy("id").
		Limit(1).Pluck[string](ctx, column)
	if err != nil || len(used) == 0 {
		return value, err
	}

	return used[0], nil
}

// Publishable dice por qué product no se puede publicar; vacío = sí se puede.
func Publishable(product *models.Product) string {
	switch {
	case !product.ForSale:
		return "Este producto es solo de uso interno."
	case slices.ContainsFunc(product.Variants, func(v models.ProductVariant) bool { return v.Price == 0 }):
		return "Ponle precio a todas las variantes antes de publicar."
	}

	return ""
}

// Image es una foto con su dirección.
type Image struct {
	models.ProductImage
	URL string `json:"url"`
}

// View es un producto como lo lee la app.
type View struct {
	models.Product
	Images []Image `json:"images"`
}

// NewView arma la vista de product, con sus variantes ya cargadas.
func NewView(product models.Product) View {
	view := View{Product: product, Images: []Image{}}
	for _, image := range product.Images.V {
		view.Images = append(view.Images, Image{ProductImage: image, URL: models.PublicURL(image.Path)})
	}

	return view
}

// NormalizeBarcode quita los espacios del código de barras.
func NormalizeBarcode(barcode string) string { return strings.Join(strings.Fields(barcode), "") }

func invalid(field, message string) error {
	var fields validation.Errors
	fields.Add(field, message)

	return &web.InputError{Fields: fields}
}
