package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createConversationsTable crea el chat: conversaciones, sus miembros y sus
// mensajes.
//
// Una conversación "customer" es la de un cliente con el spa: una por
// cliente (customer_id único) y la ve y responde todo el personal con el
// permiso. "group" y "direct" son entre miembros: grupos (internos o con
// clientes) y mensajes directos entre dos del personal.
//
// user_id, customer_id y created_by no son llaves foráneas: la conversación
// se queda aunque una cuenta se cierre.
func createConversationsTable(ctx context.Context) error {
	err := schema.Create(ctx, "conversations", func(table *schema.Blueprint) {
		table.ID()
		table.Enum("kind", "customer", "group", "direct")
		table.BigInteger("customer_id").Nullable().Unique()
		table.String("title").Length(80).Nullable()
		table.BigInteger("created_by").Nullable()
		table.Timestamp("last_message_at").Nullable().Index()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	// En "customer" el cliente es miembro; el personal entra como miembro
	// la primera vez que lee o escribe, para llevar lo que ya leyó.
	err = schema.Create(ctx, "conversation_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.BigInteger("user_id").Index()
		table.Timestamp("last_read_at").Nullable()
		table.Timestamps()

		table.Unique("conversation_id", "user_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		// user_id nil es un mensaje del sistema (ej. "Laura agregó a Ana").
		table.BigInteger("user_id").Nullable()
		table.Enum("kind", "text", "image", "file", "audio", "system")
		table.Text("body").Default("")
		table.JSONB("attachment").Nullable()
		table.Timestamps()

		table.Index("conversation_id", "id")
	})
}
