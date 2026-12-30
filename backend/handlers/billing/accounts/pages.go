package accounts

import (
	"context"
	"fmt"
	"strconv"

	"app/billing"
	bookings "app/booking"
	"app/catalog"
	"app/models"
	"app/ui"
)

// IndexPage es "Mis cuentas" con el saldo a favor.
type IndexPage struct {
	ui.Page
	Balance  string
	Accounts []Card
}

func NewIndexPage(ctx context.Context, views []billing.View, balance int64) IndexPage {
	page := IndexPage{Page: ui.NewPage(ctx, "Mis cuentas", ui.SectionAccounts)}
	if balance > 0 {
		page.Balance = catalog.Money(balance)
	}
	for _, view := range views {
		page.Accounts = append(page.Accounts, NewCard(view))
	}

	return page
}

// ShowPage es el detalle de una cuenta, con lo que puede hacer el titular.
type ShowPage struct {
	ui.Page
	Account Card
	// Balance es el saldo a favor que alcanza para esta cuenta ("" = nada).
	Balance string
	// Returned es la vuelta desde Wompi: el pago se confirma con el evento.
	Returned bool
}

func NewShowPage(ctx context.Context, view billing.View, balance int64, returned bool) ShowPage {
	page := ShowPage{Page: ui.NewPage(ctx, "Cuenta", ui.SectionAccounts), Account: NewCard(view), Returned: returned}
	if balance > 0 && view.Due > 0 {
		page.Balance = catalog.Money(min(balance, view.Due))
	}

	return page
}

// Card es una cuenta lista para mostrar.
type Card struct {
	ID         string
	Day        string
	Status     string
	StatusTone string
	Total      string
	Paid       string
	Due        string
	Pending    bool
	Online     bool
	Code       string
	VoidReason string
	Groups     []Group
	Payments   []PaymentRow
	Requested  []string
}

// Group son las líneas de una persona ("" = de toda la cuenta).
type Group struct {
	Person string
	Lines  []LineRow
}

type LineRow struct {
	Description string
	Amount      string
	Reason      string
	Discount    bool
}

type PaymentRow struct {
	Method string
	Amount string
	Status string
	Date   string
	// Receipt es la dirección de la imagen del pago, si tiene.
	Receipt string
}

func NewCard(view billing.View) Card {
	card := Card{
		ID:         strconv.FormatInt(view.ID, 10),
		Day:        billingDay(view),
		Status:     StatusLabel(view.Status),
		StatusTone: tone(view.Status),
		Total:      catalog.Money(view.Total),
		Paid:       catalog.Money(view.Paid - view.Credited),
		Due:        catalog.Money(view.Due),
		Pending:    view.Status == models.AccountPending && view.Due > 0,
		Online:     view.OnlineEnabled,
		VoidReason: view.VoidReason,
	}
	if view.DiscountCode != nil {
		card.Code = *view.DiscountCode
	}
	index := map[string]int{}
	for _, line := range view.Lines {
		person := ""
		if view.ShowNames {
			person = line.PersonName
		}
		i, ok := index[person]
		if !ok {
			i = len(card.Groups)
			index[person] = i
			card.Groups = append(card.Groups, Group{Person: person})
		}
		card.Groups[i].Lines = append(card.Groups[i].Lines, LineRow{
			Description: line.Description, Amount: catalog.Money(line.Amount()), Reason: line.Reason, Discount: line.Amount() < 0,
		})
	}
	for _, payment := range view.Payments {
		if payment.Status == models.PaymentDeclined {
			continue
		}
		row := PaymentRow{
			Method: MethodLabel(payment.Method), Amount: catalog.Money(payment.Amount), Date: bookings.When(payment.CreatedAt),
		}
		if payment.Status == models.PaymentPending {
			row.Status = "En proceso"
		}
		if payment.Receipt != nil {
			row.Receipt = fmt.Sprintf("/accounts/%d/payments/%d/receipt", view.ID, payment.ID)
		}
		card.Payments = append(card.Payments, row)
	}
	for _, r := range view.Requested {
		card.Requested = append(card.Requested, r.PersonName+": pidió "+r.Requested.ServiceName+", se hizo "+r.Charged.ServiceName)
	}

	return card
}

// StatusLabel es el estado de la cuenta para mostrar.
func StatusLabel(status models.AccountStatus) string {
	switch status {
	case models.AccountPaid:
		return "Pagada"
	case models.AccountVoid:
		return "Anulada"
	}

	return "Pendiente"
}

func tone(status models.AccountStatus) string {
	switch status {
	case models.AccountPaid:
		return "success"
	case models.AccountVoid:
		return "neutral"
	}

	return "warning"
}

// MethodLabel es el método de pago para mostrar.
func MethodLabel(method models.PaymentMethod) string {
	switch method {
	case models.PayCash:
		return "Efectivo"
	case models.PayBalance:
		return "Saldo a favor"
	case models.PayTransfer:
		return "Transferencia"
	case models.PayCard:
		return "Tarjeta"
	}

	return "En línea"
}

func billingDay(view billing.View) string {
	if view.AppointmentStartsAt == nil {
		return "Compra en el local del " + bookings.LongDay(view.CreatedAt)
	}

	return "Cita del " + bookings.LongDay(*view.AppointmentStartsAt)
}
