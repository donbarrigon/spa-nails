package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createHistoryTable crea el historial: quién hizo qué acción sobre qué
// registro. data es el registro completo como quedó (o como estaba, al
// borrarlo), en JSONB. user_id no es una llave foránea: el historial se
// queda aunque la cuenta se borre.
func createHistoryTable(ctx context.Context) error {
	return schema.Create(ctx, "history", func(table *schema.Blueprint) {
		table.ID()
		table.Enum("action", "create", "update", "delete", "restore", "force_delete")
		table.BigInteger("user_id").Nullable().Index()
		table.String("entity").Length(60)
		table.BigInteger("entity_id")
		table.JSONB("data").Nullable()
		table.Text("description").Nullable()
		table.Timestamp("created_at")

		table.Index("entity", "entity_id", "created_at")
	})
}
