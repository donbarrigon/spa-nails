package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTimeOffsTable crea los bloqueos del personal (fuera de servicio), de
// horas o de días.
func createTimeOffsTable(ctx context.Context) error {
	return schema.Create(ctx, "time_offs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.String("reason").Length(200).Default("")
		table.Timestamps()

		table.Index("user_id", "starts_at")
	})
}
