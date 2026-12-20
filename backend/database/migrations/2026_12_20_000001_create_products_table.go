package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createProductsTable crea los productos de la tienda y sus variantes.
// product_id no es llave foránea: con el producto en la papelera sus
// variantes se quedan, con su código de barras apartado, por si vuelve.
func createProductsTable(ctx context.Context) error {
	err := schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.String("brand").Length(60).Default("")
		table.String("category").Length(40)
		table.Text("description").Default("")
		table.Boolean("for_sale").Default(true)
		table.Boolean("internal_use").Default(false)
		// images es la galería en orden: [{path, variant_id}].
		table.JSONB("images").Default("[]")
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Index("name")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "product_variants", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("product_id").Index()
		table.String("name").Length(60).Default("")
		table.String("barcode").Length(32).Nullable().Unique()
		// price es el de venta, en pesos.
		table.BigInteger("price").Default(0)
		table.Integer("position").Default(0)
		table.Timestamps()
	})
}
