package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAccountsTable crea las cuentas (una por cita, a nombre del titular),
// sus líneas y pagos, y el saldo a favor de cada usuario. user_id, created_by
// y recorded_by no son llaves foráneas, como en las citas: una cuenta cerrada
// va a la papelera y puede volver.
//
// A la cita le agrega cómo piensa pagar el cliente, y al ítem lo pedido (si
// al cerrar el servicio se cambió) y la promoción congelada al reservar.
func createAccountsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.Enum("payment_method", "cash", "online").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "appointment_items", func(table *schema.Blueprint) {
		// requested es el servicio con extras que se pidió, si al cerrar se
		// cobró otro: lo pedido frente a lo cobrado.
		table.JSONB("requested").Nullable()
		table.BigInteger("promotion_id").Nullable()
		table.String("promotion_name").Length(80).Default("")
		table.BigInteger("promotion_discount").Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "discount_codes", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(30).Unique()
		table.Enum("kind", "percent", "amount")
		table.BigInteger("value")
		// service_ids vacío = todo el catálogo.
		table.JSONB("service_ids").Default("[]")
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.Integer("max_uses").Nullable()
		table.Integer("max_uses_per_user").Nullable()
		// user_id es el único usuario que puede usarlo, si se asignó.
		table.BigInteger("user_id").Nullable().Index()
		table.Enum("reason", "birthday", "compensation", "referral", "local_cancellation", "other")
		table.Text("note").Default("")
		table.Integer("uses").Default(0)
		table.BigInteger("created_by").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("appointment_id").Unique().Constrained().CascadeOnDelete()
		table.BigInteger("user_id").Nullable().Index()
		table.String("customer_name").Length(120)
		// show_names agrupa las líneas por persona.
		table.Boolean("show_names").Default(true)
		table.Enum("status", "pending", "paid", "void").Default("pending")
		table.BigInteger("total").Default(0)
		// paid es lo pagado aprobado; credited, lo que de eso pasó al saldo a
		// favor porque la cuenta bajó o se anuló.
		table.BigInteger("paid").Default(0)
		table.BigInteger("credited").Default(0)
		table.BigInteger("discount_code_id").Nullable()
		table.Text("void_reason").Default("")
		table.BigInteger("voided_by").Nullable()
		table.Timestamp("voided_at").Nullable()
		// ready_notified_at es cuándo se le avisó al titular que la cuenta
		// está lista.
		table.Timestamp("ready_notified_at").Nullable()
		table.Timestamps()

		table.Index("status", "user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "account_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.Enum("kind", "service", "extra", "home", "surcharge", "manual", "discount")
		table.String("description").Length(160)
		// unit_price va en pesos; negativo en los descuentos.
		table.BigInteger("unit_price")
		table.Integer("quantity").Default(1)
		// auto son las líneas que salen de los ítems (servicio, extras y su
		// descuento): se rehacen cuando la cita cambia. Las demás se quedan.
		table.Boolean("auto").Default(false)
		table.BigInteger("item_id").Nullable()
		// source_id es el extra, la promoción o el código de origen.
		table.BigInteger("source_id").Nullable()
		table.String("person_name").Length(60).Default("")
		table.Text("reason").Default("")
		table.BigInteger("created_by").Nullable()
		table.Integer("position").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "account_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.Enum("method", "cash", "online", "balance")
		table.BigInteger("amount")
		// Los pagos en línea quedan pending hasta que Wompi avisa.
		table.Enum("status", "pending", "approved", "declined").Default("approved")
		table.String("reference").Length(80).Nullable().Unique()
		table.String("transaction_id").Length(80).Nullable()
		table.BigInteger("recorded_by").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "discount_code_uses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("discount_code_id").Constrained().CascadeOnDelete()
		table.BigInteger("user_id").Nullable()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "balance_movements", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Index()
		// amount entra positivo (saldo a favor) y sale negativo (pago o
		// devolución).
		table.BigInteger("amount")
		table.Enum("kind", "credit", "payment", "refund")
		table.BigInteger("account_id").Nullable()
		table.Text("note").Default("")
		table.BigInteger("created_by").Nullable()
		table.Timestamps()
	})
}
