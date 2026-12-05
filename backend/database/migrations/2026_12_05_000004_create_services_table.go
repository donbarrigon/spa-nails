package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createServicesTable crea los servicios del catálogo. draft es lo que se
// edita y published lo que ve el cliente (null si nunca se publicó): los dos
// son el mismo JSON (models.ServiceContent).
func createServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "services", func(table *schema.Blueprint) {
		table.ID()
		table.JSONB("draft")
		table.JSONB("published").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Integer("position")
		table.Timestamps()

		table.Index("position")
	})
}
