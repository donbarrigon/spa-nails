package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPermissionsTable crea los permisos que se asignan a los roles (ej.
// catalog.manage). El nombre es único: es lo que se guarda en roles.permissions
// y users.permissions.
func createPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(80).Unique()
		table.String("description")
		table.Timestamps()
	})
}
