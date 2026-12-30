package billing

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/notify"
	"app/wompi"
)

// StartOnline deja un pago en línea pendiente por lo que falta y responde
// su referencia y el monto. Wompi confirma el pago después, con un evento.
func StartOnline(ctx context.Context, account *models.Account) (models.AccountPayment, error) {
	if account.Status == models.AccountVoid {
		return models.AccountPayment{}, ErrVoid
	}
	if account.Due() <= 0 {
		return models.AccountPayment{}, web.Errorf(http.StatusConflict, "Esta cuenta ya está pagada.")
	}
	if err := CheckStock(ctx, account); err != nil {
		return models.AccountPayment{}, err
	}
	reference := fmt.Sprintf("C%d-%s", account.ID, rand.Text()[:12])
	payment := models.AccountPayment{
		AccountID: account.ID, Method: models.PayOnline, Amount: account.Due(), Status: models.PaymentPending,
		Reference: &reference, RecordedBy: history.Actor(ctx),
	}

	return payment, model.Create(ctx, &payment)
}

// Confirm aplica un evento de Wompi al pago de su referencia: aprobado (si
// el monto coincide) o rechazado. Un evento repetido o de un pago que ya se
// resolvió no cambia nada. Responde false si la referencia no es nuestra.
func Confirm(ctx context.Context, transaction wompi.Transaction) (bool, error) {
	payment, err := model.Query[models.AccountPayment]().WhereEq("reference", transaction.Reference).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil || payment.Status != models.PaymentPending {
		return err == nil, err
	}

	status := models.PaymentDeclined
	switch transaction.Status {
	case wompi.Pending:
		return true, nil
	case wompi.Approved:
		if transaction.AmountInCents == payment.Amount*100 && transaction.Currency == "COP" {
			status = models.PaymentApproved
		}
	}
	err = model.Update(ctx, &payment, db.Values{"status": status, "transaction_id": transaction.ID})
	if err != nil {
		return true, err
	}
	if err := history.RecordBy(ctx, nil, models.ActionUpdate, &payment, "Account payment online "+string(status)); err != nil {
		return true, err
	}
	account, err := model.Query[models.Account]().LockForUpdate().Find(ctx, payment.AccountID)
	if err != nil {
		return true, err
	}
	if err := settle(ctx, &account, false); err != nil {
		return true, err
	}
	if account.UserID == nil {
		return true, nil
	}

	notice := notify.Notice{
		Kind: "account.payment", Outside: true, Link: Link(account.ID), Tag: fmt.Sprintf("account-%d", account.ID),
	}
	switch {
	case status == models.PaymentDeclined:
		notice.Title, notice.Body = "No se pudo hacer el pago", "Wompi no aprobó el pago. Puedes intentarlo otra vez."
	case account.Status == models.AccountVoid:
		notice.Title = "Recibimos tu pago"
		notice.Body = fmt.Sprintf("La cuenta ya estaba anulada: %s quedan como saldo a favor.", catalog.Money(payment.Amount))
	default:
		notice.Title = "Recibimos tu pago de " + catalog.Money(payment.Amount)
		notice.Body = "Gracias."
		if due := account.Due(); due > 0 {
			notice.Body = "Falta " + catalog.Money(due) + "."
		}
	}

	return true, notify.Users(ctx, notice, *account.UserID)
}
