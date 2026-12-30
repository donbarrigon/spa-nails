// Package accountpayments registra un pago en el local: en efectivo, por
// transferencia o con tarjeta (estas dos con la imagen del pago), o con el
// saldo a favor del cliente. Lo hace quien atiende la cita o abrió la venta,
// o el encargado.
package accountpayments

import (
	"context"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/policies"
)

type Payment struct {
	Method models.PaymentMethod `json:"method"`
	// Amount en pesos; 0 = todo lo que falta.
	Amount int64 `json:"amount"`
	// Receipt es el pantallazo o la foto del pago: obligatorio en
	// transferencia y tarjeta.
	Receipt *web.Upload `json:"receipt"`
}

func (f *Payment) Rules() validation.Rules {
	receipt := []validation.Rule{rule.Mimes("jpg", "png", "webp"), rule.Max(10 * 1024)}
	if f.Method.NeedsReceipt() {
		receipt = append(receipt, rule.Required.Message("Sube la imagen del pago: el pantallazo o la foto del comprobante."))
	}

	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In(models.PayCash, models.PayTransfer, models.PayCard, models.PayBalance)),
		rule.Field(&f.Amount, rule.Min(0)),
		rule.Field(&f.Receipt, receipt...),
	)
}

// Store registra el pago. Responde la cuenta.
func Store(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.RecordAccountPayment)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Payment]()
	if err != nil {
		return web.Fail(err)
	}
	amount := form.Amount
	if amount == 0 {
		amount = account.Due()
	}

	var receipt *models.FileAttachment
	disk := storage.Use("local")
	if form.Receipt != nil && form.Method.NeedsReceipt() {
		path, err := form.Receipt.Store(r, disk, "payments")
		if err != nil {
			return web.Fail(err)
		}
		receipt = &models.FileAttachment{
			Path: path, Name: "pago." + form.Receipt.Extension(), Mime: form.Receipt.ContentType(), Size: form.Receipt.Size,
		}
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		return billing.Pay(ctx, &account, form.Method, amount, receipt)
	})
	if err != nil {
		if receipt != nil {
			if err := disk.Delete(r, receipt.Path); err != nil {
				slog.WarnContext(r, "payment receipt: delete", "path", receipt.Path, "error", err)
			}
		}
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
