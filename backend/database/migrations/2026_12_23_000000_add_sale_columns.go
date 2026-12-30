package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addSaleColumns deja cuentas sin cita (venta en el local) con productos,
// pagos por transferencia o tarjeta con su imagen, y el IVA preparado: una
// tarifa por producto (la del servicio va en su contenido) que cada línea
// congela junto con su valor.
func addSaleColumns(ctx context.Context) error {
	err := schema.Alter(ctx, "accounts", func(table *schema.Blueprint) {
		table.BigInteger("appointment_id").Nullable().Change()
		// created_by es quien abrió la cuenta sin cita: la ve y la cobra.
		table.BigInteger("created_by").Nullable().Index()
		// tax es el IVA incluido en el total.
		table.BigInteger("tax").Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "account_lines", func(table *schema.Blueprint) {
		table.Enum("kind", "service", "extra", "home", "surcharge", "manual", "discount", "product").Change()
		table.BigInteger("variant_id").Nullable()
		// unit_cost es el costo promedio al vender: lo que costó lo vendido.
		table.BigInteger("unit_cost").Default(0)
		// tax_rate es el porcentaje de IVA congelado y tax_amount, el IVA
		// incluido en la línea.
		table.Integer("tax_rate").Default(0)
		table.BigInteger("tax_amount").Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "account_payments", func(table *schema.Blueprint) {
		table.Enum("method", "cash", "online", "balance", "transfer", "card").Change()
		// receipt es el pantallazo o la foto del pago (disco privado).
		table.JSONB("receipt").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.Integer("tax_rate").Default(0)
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update trash set data = '{"tax_rate": 0}'::jsonb || data where entity = 'products'`); err != nil {
		return err
	}

	return schema.Alter(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.BigInteger("account_id").Nullable()
	})
}
