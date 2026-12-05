package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTrashTable crea la papelera: el soft delete. El registro borrado se
// mueve aquí completo (data, JSONB con todas sus columnas) y sale de su
// tabla; se recupera con su id original o se borra del todo.
func createTrashTable(ctx context.Context) error {
	return schema.Create(ctx, "trash", func(table *schema.Blueprint) {
		table.ID()
		table.String("entity").Length(60)
		table.BigInteger("entity_id")
		table.JSONB("data")
		table.BigInteger("deleted_by").Nullable()
		table.Timestamp("deleted_at").Index()

		table.Unique("entity", "entity_id")
	})
}
