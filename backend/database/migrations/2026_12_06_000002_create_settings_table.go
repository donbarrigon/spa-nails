package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSettingsTable crea la configuración que edita el admin (plazos,
// intervalos de la agenda...), un JSON por clave.
func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Length(60).Unique()
		table.JSONB("value")
		table.Timestamps()
	})
}
