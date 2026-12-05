package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createRolesTable crea los roles con sus permisos: una lista JSON de nombres
// de la tabla permissions. El nombre del rol es único.
func createRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(50).Unique()
		table.JSONB("permissions").Default("[]")
		table.String("description")
		table.Timestamps()
	})
}
