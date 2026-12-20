package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addNoticeColumns marca lo que ya se avisó, para no repetirlo: el
// recordatorio de la cita, el ítem que venció sin confirmar y la promoción
// que ya se envió a quienes aceptaron recibirlas.
func addNoticeColumns(ctx context.Context) error {
	err := schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.Timestamp("reminded_at").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "appointment_items", func(table *schema.Blueprint) {
		table.Timestamp("unconfirmed_notified_at").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "promotions", func(table *schema.Blueprint) {
		table.Timestamp("announced_at").Nullable()
	})
}
