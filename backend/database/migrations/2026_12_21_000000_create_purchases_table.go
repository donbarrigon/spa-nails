package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createPurchasesTable crea el inventario (existencias y costos en cada
// variante, y sus movimientos), los proveedores, las órdenes y las compras.
// Los IDs entre ellas no son llaves foráneas, como en los productos: lo que
// va a la papelera puede volver.
func createPurchasesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "product_variants", func(table *schema.Blueprint) {
		table.BigInteger("stock_store").Default(0)
		table.BigInteger("stock_spa").Default(0)
		table.BigInteger("min_store").Default(0)
		table.BigInteger("min_spa").Default(0)
		// average_cost es el promedio ponderado de lo que hay; last_cost, el
		// de la última compra, para rellenar la siguiente.
		table.BigInteger("average_cost").Default(0)
		table.BigInteger("last_cost").Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("variant_id").Index()
		table.Enum("location", "store", "spa")
		table.String("kind").Length(20)
		table.BigInteger("quantity")
		table.BigInteger("balance")
		table.BigInteger("unit_cost").Default(0)
		table.BigInteger("purchase_id").Nullable()
		table.Text("reason").Default("")
		table.BigInteger("created_by").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "suppliers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.String("tax_id").Length(30).Default("")
		table.String("phone").Length(30).Default("")
		table.String("email").Length(120).Default("")
		table.Text("note").Default("")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "purchase_orders", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("supplier_id").Index()
		table.String("supplier_name").Length(120)
		table.JSONB("lines").Default("[]")
		table.Text("note").Default("")
		table.Timestamp("closed_at").Nullable()
		table.BigInteger("created_by").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "purchases", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("supplier_id")
		table.String("supplier_name").Length(120)
		table.BigInteger("purchase_order_id").Nullable().Index()
		table.String("invoice_number").Length(40)
		table.Date("invoice_date").Nullable()
		table.BigInteger("invoice_total").Nullable()
		table.JSONB("file").Nullable()
		table.Text("note").Default("")
		table.Enum("status", "open", "closed").Default("open")
		table.BigInteger("holder_id")
		table.Timestamp("received_at").Nullable()
		table.BigInteger("created_by").Nullable()
		table.Timestamps()

		// La misma factura no se ingresa dos veces.
		table.Unique("supplier_id", "invoice_number")
	})
	if err != nil {
		return err
	}
	// Cada persona tiene un solo ingreso abierto.
	_, err = db.Exec(ctx, "create unique index purchases_open_holder_unique on purchases (holder_id) where status = 'open'")
	if err != nil {
		return err
	}

	return schema.Create(ctx, "purchase_lines", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("purchase_id")
		table.BigInteger("variant_id").Index()
		table.String("description").Length(250)
		table.BigInteger("quantity")
		table.BigInteger("unit_cost")
		table.BigInteger("applied_quantity").Default(0)
		table.BigInteger("applied_cost").Default(0)
		table.Timestamps()

		table.Unique("purchase_id", "variant_id")
	})
}
