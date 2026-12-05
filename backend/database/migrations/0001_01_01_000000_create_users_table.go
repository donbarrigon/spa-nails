package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

// createUsersTable crea los usuarios: clientes y empleados (employee). Apodo,
// correo y teléfono son únicos; google_sub también, cuando existe.
//
// roles y permissions son listas JSON de nombres. Al registrarse, el usuario
// recibe el rol customer y una copia de sus permisos (ver models.User.Creating).
// Una cuenta cerrada se mueve a trash (ver el paquete trash).
func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("nickname").Length(30).Unique()
		table.String("name").Length(120)
		table.String("email").Unique()
		table.String("phone").Length(20).Unique()
		table.String("pending_email").Nullable()
		table.String("pending_phone").Length(20).Nullable()
		table.String("password")
		table.JSONB("roles").Default("[]")
		table.JSONB("permissions").Default("[]")

		table.String("avatar").Default("")
		table.String("banner").Default("")
		table.Date("birthdate").Nullable()
		table.Enum("document_type", "CC", "CE", "TI", "PP", "PPT", "NIT").Nullable()
		table.String("document").Length(30).Nullable()
		table.String("address").Nullable()
		table.String("city").Length(80).Nullable()
		table.JSONB("preferences").Default("{}")
		table.JSONB("employee").Nullable()
		table.JSONB("notifications").Default(`{"appointments":[],"promotions":[],"promotions_seen_at":null}`)

		table.RememberToken()
		table.Timestamp("email_verified_at").Nullable()
		table.Timestamp("phone_verified_at").Nullable()
		table.Enum("two_factor", "email", "whatsapp", "totp").Nullable()
		table.Text("totp_secret").Nullable()
		table.Timestamp("totp_confirmed_at").Nullable()
		table.BigInteger("totp_last_step").Nullable()
		table.String("google_sub").Nullable().Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
