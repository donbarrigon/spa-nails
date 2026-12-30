package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addStockReviewColumns deja que los productos de una cuenta salgan de la
// tienda al quedar pagada (stock_out es cuántos ya salieron), que el
// encargado revise al anular si volvieron, y que los códigos elijan por
// separado servicios y productos.
func addStockReviewColumns(ctx context.Context) error {
	err := schema.Alter(ctx, "account_lines", func(table *schema.Blueprint) {
		table.Integer("stock_out").Default(0)
		// return_status: al anular, pending hasta que el encargado diga si
		// volvieron a la tienda (returned) o no (kept).
		table.Enum("return_status", "pending", "returned", "kept").Nullable()
	})
	if err != nil {
		return err
	}
	// Lo vendido antes ya había salido al agregarlo.
	if _, err := db.Exec(ctx, `update account_lines set stock_out = quantity where kind = 'product'`); err != nil {
		return err
	}

	err = schema.Alter(ctx, "discount_codes", func(table *schema.Blueprint) {
		table.Enum("service_scope", "all", "some", "none").Default("all")
		table.Enum("product_scope", "all", "some", "none").Default("none")
		table.JSONB("product_ids").Default("[]")
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update discount_codes set service_scope = 'some' where jsonb_array_length(service_ids) > 0`)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update trash set data = jsonb_build_object(
			'service_scope', case when jsonb_array_length(coalesce(data->'service_ids', '[]')) > 0 then 'some' else 'all' end,
			'product_scope', 'none', 'product_ids', '[]'::jsonb) || data
		where entity = 'discount_codes'`)

	return err
}
