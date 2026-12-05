package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createExtrasTable crea los extras del catálogo (figuritas, piedras...). El
// precio y la duración son sugeridos: cada servicio pone los suyos.
func createExtrasTable(ctx context.Context) error {
	return schema.Create(ctx, "extras", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(60)
		table.String("description").Length(300).Default("")
		table.String("category").Length(40)
		table.BigInteger("suggested_price")
		table.Integer("suggested_duration_min")
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Index("name")
	})
}
