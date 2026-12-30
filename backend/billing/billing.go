// Package billing son las cuentas (no facturas), con copia de cada línea. La
// de una cita es una por cita, a nombre del titular: se genera al cerrar el
// primer servicio, al cobrar un recargo o cuando el cliente paga por
// adelantado; desde ahí sigue a la cita: si un ítem se cancela o se cambia,
// sus líneas se rehacen. Una venta en el local es una cuenta sin cita (Open).
// A las dos se les agregan productos, que salen del inventario (sale.go).
// Se paga en efectivo, transferencia o tarjeta (lo marca el personal; las dos
// últimas con la imagen del pago), en línea con Wompi o con el saldo a
// favor, en uno o varios pagos.
//
// Lo pagado de más en línea o con saldo (porque la cuenta bajó o se anuló)
// pasa al saldo a favor del titular.
package billing

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/notify"
)

// Link es la cuenta en "Mis cuentas": la pantalla que abren los avisos.
func Link(id int64) string { return fmt.Sprintf("/accounts/%d", id) }

// Accounts son las cuentas con sus líneas y pagos en orden.
func Accounts() *model.Builder[models.Account] {
	return model.Query[models.Account]().
		WithQuery("lines", func(q *model.Builder[models.AccountLine]) *model.Builder[models.AccountLine] {
			return q.OrderBy("position").OrderBy("id")
		}).
		WithQuery("payments", func(q *model.Builder[models.AccountPayment]) *model.Builder[models.AccountPayment] {
			return q.OrderBy("id")
		})
}

// appointmentOf es la cita con sus ítems en orden; sin id (venta en el
// local), una cita vacía.
func appointmentOf(ctx context.Context, id *int64) (models.Appointment, error) {
	if id == nil {
		return models.Appointment{}, nil
	}

	return model.Query[models.Appointment]().
		WithQuery("items", func(q *model.Builder[models.AppointmentItem]) *model.Builder[models.AppointmentItem] {
			return q.OrderBy("position")
		}).
		Find(ctx, *id)
}

// Ensure es la cuenta de la cita: la crea si no existe y la pone al día.
func Ensure(ctx context.Context, appointment *models.Appointment) (models.Account, error) {
	people := map[string]bool{}
	for _, item := range appointment.Items {
		people[item.PersonName] = true
	}
	account, created, err := model.FirstOrCreate[models.Account](ctx,
		db.Values{"appointment_id": appointment.ID},
		db.Values{
			"user_id": appointment.UserID, "customer_name": appointment.CustomerName, "show_names": len(people) > 1,
			"status": models.AccountPending,
		})
	if err != nil {
		return account, err
	}
	if created {
		if err := history.Record(ctx, models.ActionCreate, &account, "Account create"); err != nil {
			return account, err
		}
	}
	if err := Sync(ctx, &account, appointment); err != nil {
		return account, err
	}

	return account, nil
}

// SyncAppointment pone al día la cuenta de la cita, si tiene.
func SyncAppointment(ctx context.Context, appointment *models.Appointment) error {
	account, err := model.Query[models.Account]().WhereEq("appointment_id", appointment.ID).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return Sync(ctx, &account, appointment)
}

// Sync rehace las líneas que salen de los ítems en pie (servicio, extras y
// el mejor descuento: la promoción congelada en cada ítem o el código de la
// cuenta, nunca los dos) y recalcula. Una cuenta anulada no cambia.
func Sync(ctx context.Context, account *models.Account, appointment *models.Appointment) error {
	if account.Status == models.AccountVoid {
		return nil
	}
	if _, err := model.Query[models.AccountLine]().WhereEq("account_id", account.ID).WhereEq("auto", true).Delete(ctx); err != nil {
		return err
	}

	var code *models.DiscountCode
	if account.DiscountCodeID != nil {
		found, err := model.Query[models.DiscountCode]().Find(ctx, *account.DiscountCodeID)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if err == nil {
			code = &found
		}
	}
	products, err := productLines(ctx, account.ID)
	if err != nil {
		return err
	}
	promoTotal, codeTotal := Discounts(appointment.Items, products, code)
	useCode := code != nil && codeTotal > 0 && codeTotal >= promoTotal
	rates, err := serviceRates(ctx, appointment.Items)
	if err != nil {
		return err
	}

	var lines []models.AccountLine
	codeRate := -1
	for _, item := range appointment.Items {
		if !item.Status.IsActive() {
			continue
		}
		base, rate := item.Position*100, rates[item.ServiceID]
		lines = append(lines, models.AccountLine{
			Kind: models.LineService, Description: item.ServiceName, UnitPrice: item.ServicePrice,
			ItemID: &item.ID, SourceID: &item.ServiceID, PersonName: item.PersonName, Position: base, TaxRate: rate,
		})
		for i, extra := range item.Extras.V {
			lines = append(lines, models.AccountLine{
				Kind: models.LineExtra, Description: extra.Name, UnitPrice: extra.Price, TaxRate: rate,
				ItemID: &item.ID, SourceID: new(int64(extra.ExtraID)), PersonName: item.PersonName, Position: base + 1 + i,
			})
		}
		if !useCode && item.PromotionDiscount > 0 {
			lines = append(lines, models.AccountLine{
				Kind: models.LineDiscount, Description: "Promoción: " + item.PromotionName, UnitPrice: -item.PromotionDiscount,
				ItemID: &item.ID, SourceID: item.PromotionID, PersonName: item.PersonName, Position: base + 50, TaxRate: rate,
			})
		}
		if useCode && code.Applies(item.ServiceID) {
			codeRate = sameRate(codeRate, rate)
		}
	}
	for _, product := range products {
		if useCode && code.AppliesProduct(product.ProductID) {
			codeRate = sameRate(codeRate, product.TaxRate)
		}
	}
	if useCode {
		lines = append(lines, models.AccountLine{
			Kind: models.LineDiscount, Description: "Código " + code.Code, UnitPrice: -codeTotal,
			SourceID: &code.ID, Position: 9000, TaxRate: max(codeRate, 0),
		})
	}
	for _, line := range lines {
		line.AccountID, line.Quantity, line.Auto = account.ID, 1, true
		line.TaxAmount = models.IncludedTax(line.Amount(), line.TaxRate)
		if err := model.Create(ctx, &line); err != nil {
			return err
		}
	}

	return Settle(ctx, account)
}

// sameRate es la tarifa del código: la de lo que descuenta si todo tiene la
// misma (-1 = todavía nada); si no, va sin IVA.
func sameRate(current, rate int) int {
	switch current {
	case -1, rate:
		return rate
	default:
		return 0
	}
}

// ProductLine es un producto de la cuenta con su producto de catálogo, para
// ver si un código le aplica.
type ProductLine struct {
	models.AccountLine
	ProductID int64
}

// productLines son los productos de la cuenta (los borrados del catálogo
// quedan con ProductID 0).
func productLines(ctx context.Context, accountID int64) ([]ProductLine, error) {
	lines, err := model.Query[models.AccountLine]().WhereEq("account_id", accountID).
		WhereEq("kind", models.LineProduct).OrderBy("id").Get(ctx)
	if err != nil || len(lines) == 0 {
		return nil, err
	}
	ids := []int64{}
	for _, line := range lines {
		if line.VariantID != nil {
			ids = append(ids, *line.VariantID)
		}
	}
	variants, err := model.Query[models.ProductVariant]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	products := map[int64]int64{}
	for _, variant := range variants {
		products[variant.ID] = variant.ProductID
	}
	result := make([]ProductLine, len(lines))
	for i, line := range lines {
		result[i] = ProductLine{AccountLine: line}
		if line.VariantID != nil {
			result[i].ProductID = products[*line.VariantID]
		}
	}

	return result, nil
}

// Discounts son el descuento de las promociones de los ítems en pie y el
// que daría code sobre ellos y los productos (0 si no hay código o no
// aplica). Un código de monto fijo descuenta una vez por cuenta.
func Discounts(items []models.AppointmentItem, products []ProductLine, code *models.DiscountCode) (promo, byCode int64) {
	var eligible int64
	for _, item := range items {
		if !item.Status.IsActive() {
			continue
		}
		promo += item.PromotionDiscount
		if code != nil && code.Applies(item.ServiceID) {
			eligible += item.Price()
		}
	}
	for _, product := range products {
		if code != nil && code.AppliesProduct(product.ProductID) {
			eligible += product.Amount()
		}
	}
	if code != nil {
		byCode = code.Discount(eligible)
	}

	return promo, byCode
}

// Settle recalcula el total, lo pagado y el estado. Lo pagado de más en
// línea o con saldo pasa al saldo a favor del titular; en una cuenta
// anulada, todo lo pagado así. Al quedar pagada, sus productos salen de la
// tienda; si ya no quedan, falla.
func Settle(ctx context.Context, account *models.Account) error {
	return settle(ctx, account, true)
}

// settle es Settle; sin strict (pago en línea ya hecho) saca de la tienda lo
// que haya y lo demás queda faltando.
func settle(ctx context.Context, account *models.Account, strict bool) error {
	lines, err := model.Query[models.AccountLine]().WhereEq("account_id", account.ID).Get(ctx)
	if err != nil {
		return err
	}
	payments, err := model.Query[models.AccountPayment]().WhereEq("account_id", account.ID).
		WhereEq("status", models.PaymentApproved).Get(ctx)
	if err != nil {
		return err
	}

	var total, tax, paid, refundable int64
	for _, line := range lines {
		total += line.Amount()
		tax += line.TaxAmount
	}
	total, tax = max(total, 0), max(tax, 0)
	for _, payment := range payments {
		paid += payment.Amount
		if payment.Method != models.PayCash {
			refundable += payment.Amount
		}
	}

	owed := total
	if account.Status == models.AccountVoid {
		owed = 0
	}
	credited := account.Credited
	if excess := paid - credited - owed; excess > 0 && account.UserID != nil {
		if credit := min(excess, refundable-credited); credit > 0 {
			err := model.Create(ctx, &models.BalanceMovement{
				UserID: *account.UserID, Amount: credit, Kind: models.BalanceCredit, AccountID: &account.ID,
				Note: fmt.Sprintf("Saldo a favor de la cuenta #%d", account.ID), CreatedBy: history.Actor(ctx),
			})
			if err != nil {
				return err
			}
			credited += credit
		}
	}

	status := account.Status
	if status != models.AccountVoid {
		status = models.AccountPending
		if paid-credited >= total {
			status = models.AccountPaid
		}
	}

	if status == models.AccountPaid {
		// Lo que ya faltaba en una cuenta pagada no frena otros cambios.
		if err := takeStock(ctx, account, strict && account.Status != models.AccountPaid); err != nil {
			return err
		}
	}

	// model.Update escribe lo que difiere del struct: no tocarlo antes.
	return model.Update(ctx, account, db.Values{
		"total": total, "tax": tax, "paid": paid, "credited": credited, "status": status,
	})
}

// Reload vuelve a leer la cuenta con sus líneas y pagos.
func Reload(ctx context.Context, account *models.Account) error {
	fresh, err := Accounts().Find(ctx, account.ID)
	if err != nil {
		return err
	}
	*account = fresh

	return nil
}

// Line es una línea agregada a mano: un cargo (Amount > 0) o un descuento
// (Amount < 0) con su motivo, de un ítem o de toda la cuenta.
type Line struct {
	Kind        models.LineKind
	Description string
	Amount      int64
	Reason      string
	Item        *models.AppointmentItem
}

// AddLine agrega line a la cuenta y recalcula.
func AddLine(ctx context.Context, account *models.Account, line Line) error {
	if account.Status == models.AccountVoid {
		return ErrVoid
	}
	row := models.AccountLine{
		AccountID: account.ID, Kind: line.Kind, Description: line.Description, UnitPrice: line.Amount, Quantity: 1,
		Reason: line.Reason, CreatedBy: history.Actor(ctx), Position: 9500,
	}
	if line.Item != nil {
		row.ItemID, row.PersonName, row.Position = &line.Item.ID, line.Item.PersonName, line.Item.Position*100+60
	}
	if err := model.Create(ctx, &row); err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionCreate, &row, "Account line "+string(line.Kind)); err != nil {
		return err
	}

	return Settle(ctx, account)
}

// RemoveLine quita una línea agregada a mano.
func RemoveLine(ctx context.Context, account *models.Account, line *models.AccountLine) error {
	if account.Status == models.AccountVoid {
		return ErrVoid
	}
	if line.Auto {
		return web.Errorf(http.StatusConflict, "Esta línea sale de la cita: cambia la cita, no la cuenta.")
	}
	if line.Kind == models.LineProduct {
		return SetQuantity(ctx, account, line, 0)
	}
	if err := model.Delete(ctx, line); err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionDelete, line, "Account line delete"); err != nil {
		return err
	}

	return Settle(ctx, account)
}

// ErrVoid es la respuesta al cambiar una cuenta anulada.
var ErrVoid = web.Errorf(http.StatusConflict, "Esta cuenta está anulada.")

// Surcharge cobra el recargo por cancelar tarde: genera la cuenta de la
// cita (si no tenía) con la línea "Recargo por cancelación".
func Surcharge(ctx context.Context, appointmentID int64, amount int64, reason string) (models.Account, error) {
	appointment, err := appointmentOf(ctx, &appointmentID)
	if err != nil {
		return models.Account{}, err
	}
	account, err := Ensure(ctx, &appointment)
	if err != nil {
		return account, err
	}
	err = AddLine(ctx, &account, Line{Kind: models.LineSurcharge, Description: "Recargo por cancelación", Amount: amount, Reason: reason})

	return account, err
}

// Pay registra un pago en efectivo, transferencia o tarjeta (lo marca el
// personal; las dos últimas con receipt, la imagen ya guardada) o con el
// saldo a favor del titular. amount no pasa de lo que falta.
func Pay(ctx context.Context, account *models.Account, method models.PaymentMethod, amount int64, receipt *models.FileAttachment) error {
	if account.Status == models.AccountVoid {
		return ErrVoid
	}
	if method.NeedsReceipt() && receipt == nil {
		return invalid("receipt", "Sube la imagen del pago: el pantallazo o la foto del comprobante.")
	}
	if amount <= 0 || amount > account.Due() {
		return invalid("amount", fmt.Sprintf("El pago va de $1 a lo que falta: %s.", catalog.Money(account.Due())))
	}
	if method == models.PayBalance {
		if account.UserID == nil {
			return invalid("method", "Solo un cliente registrado tiene saldo a favor.")
		}
		balance, err := LockBalance(ctx, *account.UserID)
		if err != nil {
			return err
		}
		if amount > balance {
			return invalid("amount", fmt.Sprintf("El saldo a favor es %s.", catalog.Money(balance)))
		}
		err = model.Create(ctx, &models.BalanceMovement{
			UserID: *account.UserID, Amount: -amount, Kind: models.BalancePayment, AccountID: &account.ID,
			Note: fmt.Sprintf("Pago de la cuenta #%d", account.ID), CreatedBy: history.Actor(ctx),
		})
		if err != nil {
			return err
		}
	}
	payment := models.AccountPayment{
		AccountID: account.ID, Method: method, Amount: amount, Status: models.PaymentApproved, RecordedBy: history.Actor(ctx),
	}
	if receipt != nil {
		payment.Receipt = new(db.NewJSON(*receipt))
	}
	if err := model.Create(ctx, &payment); err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionCreate, &payment, "Account payment "+string(method)); err != nil {
		return err
	}

	return Settle(ctx, account)
}

// Void anula la cuenta: deja de cobrarse y lo pagado que no fue en efectivo
// pasa al saldo a favor. El efectivo lo devuelve el encargado a mano. Los
// productos que ya salieron quedan por revisar (ReviewReturn).
func Void(ctx context.Context, account *models.Account, reason string) error {
	if err := lockAccount(ctx, account); err != nil {
		return err
	}
	if err := markReturns(ctx, account); err != nil {
		return err
	}
	err := model.Update(ctx, account, db.Values{
		"status": models.AccountVoid, "void_reason": reason, "voided_by": history.Actor(ctx), "voided_at": date.Now(ctx),
	})
	if err != nil {
		return err
	}
	account.Status = models.AccountVoid
	if err := Settle(ctx, account); err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionUpdate, account, "Account void"); err != nil {
		return err
	}
	if account.UserID == nil {
		return nil
	}

	body := reason
	if account.Credited > 0 {
		body = strings.TrimSpace(fmt.Sprintf("Tienes %s de saldo a favor. %s", catalog.Money(account.Credited), reason))
	}

	return notify.Users(ctx, notify.Notice{
		Kind: "account.voided", Title: "Anulamos tu cuenta", Body: body, Link: Link(account.ID),
		Tag: fmt.Sprintf("account-%d", account.ID), Outside: true,
	}, *account.UserID)
}

// Balance es el saldo a favor de userID.
func Balance(ctx context.Context, userID int64) (int64, error) {
	return db.Table("balance_movements").WhereEq("user_id", userID).Sum[int64](ctx, "amount")
}

// LockBalance es el saldo a favor de userID, con sus movimientos bloqueados
// hasta el commit: dos pagos a la vez no gastan el mismo saldo.
func LockBalance(ctx context.Context, userID int64) (int64, error) {
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?, ?)", 7001, userID); err != nil {
		return 0, err
	}

	return Balance(ctx, userID)
}

// Refund registra que el encargado devolvió saldo a favor fuera de la app
// (efectivo, transferencia, Nequi o reverso en Wompi).
func Refund(ctx context.Context, userID, amount int64, note string) (models.BalanceMovement, error) {
	balance, err := LockBalance(ctx, userID)
	if err != nil {
		return models.BalanceMovement{}, err
	}
	if amount <= 0 || amount > balance {
		return models.BalanceMovement{}, invalid("amount", fmt.Sprintf("El saldo a favor es %s.", catalog.Money(balance)))
	}
	movement := models.BalanceMovement{
		UserID: userID, Amount: -amount, Kind: models.BalanceRefund, Note: note, CreatedBy: history.Actor(ctx),
	}
	if err := model.Create(ctx, &movement); err != nil {
		return movement, err
	}

	return movement, history.Record(ctx, models.ActionCreate, &movement, "Balance refund")
}

// NotifyReady avisa al titular, una sola vez, que su cuenta está lista:
// cuando ya no queda nada por atender en la cita.
func NotifyReady(ctx context.Context, account *models.Account, appointment *models.Appointment) error {
	if account.UserID == nil || account.ReadyNotifiedAt != nil || account.Status != models.AccountPending {
		return nil
	}
	if slices.ContainsFunc(appointment.Items, func(i models.AppointmentItem) bool {
		return i.Status == models.StatusPending || i.Status == models.StatusConfirmed || i.Status == models.StatusInProgress
	}) {
		return nil
	}
	if err := model.Update(ctx, account, db.Values{"ready_notified_at": date.Now(ctx)}); err != nil {
		return err
	}
	body := "Págala en el local o en línea desde Mis cuentas."
	if appointment.PaymentMethod != nil && *appointment.PaymentMethod == models.PayOnline {
		body = "Págala en línea desde Mis cuentas."
	}

	return notify.Users(ctx, notify.Notice{
		Kind: "account.ready", Title: "Tu cuenta: " + catalog.Money(account.Due()), Body: body,
		Link: Link(account.ID), Tag: fmt.Sprintf("account-%d", account.ID), Outside: true,
	}, *account.UserID)
}

// ItemClosed genera o pone al día la cuenta cuando se termina un servicio
// y avisa al titular si ya no queda nada por atender.
func ItemClosed(ctx context.Context, appointment *models.Appointment) (models.Account, error) {
	account, err := Ensure(ctx, appointment)
	if err != nil {
		return account, err
	}

	return account, NotifyReady(ctx, &account, appointment)
}

func invalid(field, message string) error {
	var fields validation.Errors
	fields.Add(field, message)

	return &web.InputError{Fields: fields}
}
