package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createClosuresTable crea los cierres del local: festivos y fechas
// especiales, un día cada uno.
func createClosuresTable(ctx context.Context) error {
	return schema.Create(ctx, "closures", func(table *schema.Blueprint) {
		table.ID()
		table.Date("date").Unique()
		table.String("name").Length(80)
		table.Timestamps()
	})
}
