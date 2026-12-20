package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createInternalOrdersTable crea los pedidos internos y los envases del spa,
// y en los productos, cuánto rinde cada envase.
func createInternalOrdersTable(ctx context.Context) error {
	err := schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.Integer("expected_services").Default(0)
		table.JSONB("service_ids").Default("[]")
	})
	if err != nil {
		return err
	}
	// Lo que ya está en la papelera se recupera con sus columnas de antes: sin
	// las nuevas, que no aceptan null, no podría volver.
	for entity, columns := range map[string]string{
		"products":         `{"expected_services": 0, "service_ids": []}`,
		"product_variants": `{"stock_store": 0, "stock_spa": 0, "min_store": 0, "min_spa": 0, "average_cost": 0, "last_cost": 0}`,
	} {
		if _, err := db.Exec(ctx, "update trash set data = ?::text::jsonb || data where entity = ?", columns, entity); err != nil {
			return err
		}
	}

	err = schema.Alter(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.BigInteger("internal_order_id").Nullable()
		table.BigInteger("container_id").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "internal_orders", func(table *schema.Blueprint) {
		table.ID()
		// lines: [{variant_id, description, requested, quantity, returned, unit_cost}].
		table.JSONB("lines").Default("[]")
		table.Text("note").Default("")
		table.BigInteger("requested_by").Index()
		table.String("requester_name").Length(120)
		table.Enum("status", "requested", "approved", "rejected", "delivered").Default("requested")
		table.Text("decision_note").Default("")
		table.BigInteger("decided_by").Nullable()
		table.Timestamp("decided_at").Nullable()
		table.BigInteger("delivered_by").Nullable()
		table.Timestamp("delivered_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "containers", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("variant_id").Index()
		table.String("description").Length(250)
		table.BigInteger("user_id").Nullable()
		table.BigInteger("opened_by")
		table.Timestamp("opened_at")
		table.BigInteger("finished_by").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()
	})
}
