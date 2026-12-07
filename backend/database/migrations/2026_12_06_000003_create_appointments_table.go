package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAppointmentsTable crea las citas y sus ítems. user_id, created_by y
// employee_id no son llaves foráneas: la cita se queda aunque una cuenta se
// cierre (va a la papelera y puede volver).
func createAppointmentsTable(ctx context.Context) error {
	err := schema.Create(ctx, "appointments", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Nullable().Index()
		table.String("customer_name").Length(120)
		table.String("customer_phone").Length(20).Nullable()
		table.Enum("source", "customer", "staff")
		table.BigInteger("created_by").Nullable()
		table.Text("notes").Default("")
		table.Timestamp("starts_at").Index()
		table.Timestamp("ends_at")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "appointment_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("appointment_id").Constrained().CascadeOnDelete()
		table.Integer("position")
		table.String("person_name").Length(60)
		table.BigInteger("service_id")
		table.String("service_name").Length(60)
		table.BigInteger("service_price")
		table.Integer("service_duration_min")
		table.JSONB("extras").Default("[]")
		table.BigInteger("employee_id")
		table.String("employee_name").Length(120)
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Enum("status", "pending", "confirmed", "rejected", "in_progress", "completed", "cancelled", "no_show")
		table.Text("status_reason").Nullable()
		table.Timestamps()

		table.Index("employee_id", "starts_at")
	})
}
