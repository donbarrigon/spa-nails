package billing

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
)

// NormalizeCode es el código como se guarda: sin espacios y en mayúsculas.
func NormalizeCode(code string) string {
	return strings.ToUpper(strings.Join(strings.Fields(code), ""))
}

// ApplyCode usa code en la cuenta, si la promoción de la cita no le da ya
// un descuento mayor (no se combinan). Cuenta el uso de forma atómica: el
// código queda bloqueado hasta el commit.
func ApplyCode(ctx context.Context, account *models.Account, text string) error {
	if account.Status != models.AccountPending {
		return web.Errorf(http.StatusConflict, "Solo se aplica un código a una cuenta por pagar.")
	}
	if account.DiscountCodeID != nil {
		return invalid("code", "Esta cuenta ya tiene un código. Quítalo para usar otro.")
	}
	code, err := model.Query[models.DiscountCode]().WhereEq("code", NormalizeCode(text)).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return invalid("code", "Este código no existe.")
	}
	if err != nil {
		return err
	}
	if message := usable(ctx, &code, account.UserID); message != "" {
		return invalid("code", message)
	}
	if account.UserID != nil && code.MaxUsesPerUser != nil {
		used, err := model.Query[models.DiscountCodeUse]().WhereEq("discount_code_id", code.ID).
			WhereEq("user_id", *account.UserID).Count(ctx)
		if err != nil {
			return err
		}
		if used >= *code.MaxUsesPerUser {
			return invalid("code", "Ya usaste este código.")
		}
	}

	appointment, err := appointmentOf(ctx, account.AppointmentID)
	if err != nil {
		return err
	}
	products, err := productLines(ctx, account.ID)
	if err != nil {
		return err
	}
	promo, byCode := Discounts(appointment.Items, products, &code)
	if byCode == 0 {
		return invalid("code", "Este código no aplica a lo que hay en esta cuenta.")
	}
	if byCode < promo {
		return invalid("code", fmt.Sprintf("La promoción de tu cita ya descuenta %s, más que el código; no se combinan.", catalog.Money(promo)))
	}

	use := models.DiscountCodeUse{DiscountCodeID: code.ID, UserID: account.UserID, AccountID: account.ID}
	if err := model.Create(ctx, &use); err != nil {
		return err
	}
	if err := model.Update(ctx, &code, db.Values{"uses": code.Uses + 1}); err != nil {
		return err
	}
	if err := model.Update(ctx, account, db.Values{"discount_code_id": code.ID}); err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionUpdate, account, "Account code "+code.Code); err != nil {
		return err
	}

	return Sync(ctx, account, &appointment)
}

// RemoveCode quita el código de la cuenta y devuelve su uso.
func RemoveCode(ctx context.Context, account *models.Account) error {
	if account.Status != models.AccountPending || account.DiscountCodeID == nil {
		return web.Errorf(http.StatusConflict, "Esta cuenta no tiene un código que se pueda quitar.")
	}
	if _, err := model.Query[models.DiscountCodeUse]().WhereEq("account_id", account.ID).Delete(ctx); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "update discount_codes set uses = greatest(uses - 1, 0) where id = ?", *account.DiscountCodeID); err != nil {
		return err
	}
	if err := model.Update(ctx, account, db.Values{"discount_code_id": nil}); err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionUpdate, account, "Account code removed"); err != nil {
		return err
	}
	appointment, err := appointmentOf(ctx, account.AppointmentID)
	if err != nil {
		return err
	}

	return Sync(ctx, account, &appointment)
}

// usable dice por qué code no se puede usar ahora (vacío = sí se puede).
func usable(ctx context.Context, code *models.DiscountCode, userID *int64) string {
	now := date.Now(ctx)
	switch {
	case code.StartsAt != nil && now.Before(*code.StartsAt):
		return "Este código todavía no está vigente."
	case code.EndsAt != nil && !now.Before(*code.EndsAt):
		return "Este código ya venció."
	case code.UserID != nil && (userID == nil || *userID != *code.UserID):
		return "Este código es de otra persona."
	case code.MaxUses != nil && code.Uses >= *code.MaxUses:
		return "Este código ya se usó todas las veces que se podía."
	}

	return ""
}

// Compensation es el código personal que da el encargado al cancelar una
// cita del cliente: para el próximo servicio, un solo uso.
type Compensation struct {
	Kind  models.DiscountKind
	Value int64
	Days  int
}

// GiveCompensation crea el código personal para userID y lo responde.
func GiveCompensation(ctx context.Context, userID int64, c Compensation, note string) (models.DiscountCode, error) {
	ends := date.Now(ctx).Add(time.Duration(c.Days) * 24 * time.Hour)
	code := models.DiscountCode{
		Code: "VUELVE-" + rand.Text()[:6], Kind: c.Kind, Value: c.Value,
		ServiceScope: models.ScopeAll, ServiceIDs: db.NewJSON([]models.ID{}), ProductScope: models.ScopeNone, ProductIDs: db.NewJSON([]models.ID{}),
		EndsAt: &ends, MaxUses: new(1), MaxUsesPerUser: new(1), UserID: &userID,
		Reason: models.ReasonLocalCancellation, Note: note, CreatedBy: history.Actor(ctx),
	}
	if err := model.Create(ctx, &code); err != nil {
		return code, err
	}

	return code, history.Record(ctx, models.ActionCreate, &code, "Discount code compensation")
}

// Describe es "20 % de descuento" o "$10.000 de descuento".
func Describe(kind models.DiscountKind, value int64) string {
	switch kind {
	case models.KindPercent:
		return fmt.Sprintf("%d %% de descuento", value)
	case models.KindPrice:
		return "precio especial de " + catalog.Money(value)
	}

	return catalog.Money(value) + " de descuento"
}
