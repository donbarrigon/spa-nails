package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTokensTable crea los tokens y códigos de un solo uso. Solo se guarda
// el SHA-256 del valor; los vencidos los borra la tarea prune-tokens.
func createTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("token_type").Length(30)
		table.String("token_hash").Length(64).Index()
		table.JSONB("data").Default("{}")
		table.Integer("attempts").Default(0)
		table.Timestamp("expires_at").Index()
		table.Timestamp("created_at")

		table.Index("user_id", "token_type")
	})
}
