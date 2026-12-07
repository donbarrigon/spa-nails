package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAppointmentRequestsTable guarda las solicitudes de cancelar o
// reprogramar fuera de plazo: aparte de los ítems, que conservan su estado
// mientras el personal decide. late_notified_at marca los ítems de los que
// ya se avisó que la persona no llegó.
func createAppointmentRequestsTable(ctx context.Context) error {
	err := schema.Create(ctx, "appointment_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("appointment_id").Constrained().CascadeOnDelete()
		table.Enum("kind", "cancel", "reschedule")
		// item_ids son los ítems a los que aplica: toda la cita, una persona o uno.
		table.JSONB("item_ids")
		table.Text("reason").Default("")
		// preferred_starts_at es el horario que pide para reprogramar.
		table.Timestamp("preferred_starts_at").Nullable()
		table.Enum("status", "pending", "approved", "rejected").Default("pending")
		table.BigInteger("created_by").Nullable()
		table.BigInteger("decided_by").Nullable()
		table.Timestamp("decided_at").Nullable()
		table.Text("decision_note").Default("")
		// surcharge es el recargo por cancelar tarde, en pesos; 0 = sin recargo.
		table.BigInteger("surcharge").Default(0)
		table.Timestamps()

		table.Index("status", "appointment_id")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "appointment_items", func(table *schema.Blueprint) {
		table.Timestamp("late_notified_at").Nullable()
	})
}
