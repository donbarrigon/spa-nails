package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPromotionsTable crea las promociones y qué promociones vio cada
// usuario (para el aviso al entrar).
func createPromotionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "promotions", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(80)
		table.Text("description").Default("")
		table.String("image").Nullable()
		table.JSONB("service_ids").Default("[]")
		// kind: percent (value %), amount (value pesos menos) o price (value es
		// el precio especial).
		table.Enum("kind", "percent", "amount", "price")
		table.BigInteger("value")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		// pinned_until pone sus servicios primero en el catálogo hasta esa fecha.
		table.Timestamp("pinned_until").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Index("published_at", "ends_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "promotion_views", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id")
		table.ForeignID("promotion_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("user_id", "promotion_id")
	})
}
