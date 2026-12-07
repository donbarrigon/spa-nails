package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createNotificationsTable crea los avisos de cada usuario (la campana) y
// los dispositivos a los que les llegan como push.
func createNotificationsTable(ctx context.Context) error {
	err := schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id")
		table.String("kind").Length(40)
		table.String("title").Length(120)
		table.Text("body").Default("")
		// link es la pantalla que abre el aviso, ej. /appointments/12.
		table.String("link").Length(200).Default("")
		table.Timestamp("read_at").Nullable()
		table.Timestamp("created_at")

		table.Index("user_id", "id")
	})
	if err != nil {
		return err
	}

	// endpoint es el token de FCM (celular) o la URL de Web Push (navegador).
	return schema.Create(ctx, "push_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Index()
		table.Enum("kind", "fcm", "webpush")
		table.Text("endpoint").Unique()
		table.String("p256dh").Length(200).Nullable()
		table.String("auth").Length(100).Nullable()
		table.String("platform").Length(20).Default("")
		table.Timestamps()
	})
}
