// Package discountcodes son los códigos de descuento en el dashboard:
// crear, editar y mandar a la papelera. Cada uso queda registrado.
package discountcodes

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
	"app/trash"
)

type Code struct {
	Code  string              `json:"code"`
	Kind  models.DiscountKind `json:"kind"`
	Value int64               `json:"value"`
	// ServiceScope vacío (app vieja) sale de ServiceIDs: sin ninguno, todos.
	ServiceScope models.CodeScope `json:"service_scope"`
	ServiceIDs   []models.ID      `json:"service_ids"`
	// ProductScope vacío = ninguno.
	ProductScope   models.CodeScope  `json:"product_scope"`
	ProductIDs     []models.ID       `json:"product_ids"`
	StartsAt       *time.Time        `json:"starts_at"`
	EndsAt         *time.Time        `json:"ends_at"`
	MaxUses        *int              `json:"max_uses"`
	MaxUsesPerUser *int              `json:"max_uses_per_user"`
	UserID         *models.ID        `json:"user_id"`
	Reason         models.CodeReason `json:"reason"`
	Note           string            `json:"note"`
}

func (f *Code) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(30), rule.Regex(`^[A-Za-z0-9_\- ]+$`)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.KindPercent, models.KindAmount)),
		rule.Field(&f.Value, rule.Required, rule.Min(1), rule.Max(100_000_000),
			rule.When(f.Kind == models.KindPercent, rule.Max(100))),
		rule.Field(&f.ServiceScope, rule.In(models.ScopeAll, models.ScopeSome, models.ScopeNone)),
		rule.Field(&f.ServiceIDs, rule.Max(100), rule.Each(rule.Distinct),
			rule.When(f.ServiceScope == models.ScopeSome, rule.Required.Message("Elige al menos un servicio."))),
		rule.Field(&f.ProductScope, rule.In(models.ScopeAll, models.ScopeSome, models.ScopeNone)),
		rule.Field(&f.ProductIDs, rule.Max(100), rule.Each(rule.Distinct),
			rule.When(f.ProductScope == models.ScopeSome, rule.Required.Message("Elige al menos un producto."))),
		rule.Field(&f.MaxUses, rule.Min(1)),
		rule.Field(&f.MaxUsesPerUser, rule.Min(1)),
		rule.Field(&f.Reason, rule.Required, rule.In(models.CodeReasons...)),
		rule.Field(&f.Note, rule.Max(300)),
	)
}

// Index son todos los códigos, los más nuevos primero.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyDiscountCode()); err != nil {
		return web.Fail(err)
	}
	all, err := model.Query[models.DiscountCode]().OrderByDesc("id").Limit(300).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if all == nil {
		all = []models.DiscountCode{}
	}

	return web.JSON(all)
}

// Store crea el código. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateDiscountCode()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}
	if response := check(r, &form, 0); response != nil {
		return response
	}
	code := models.DiscountCode{CreatedBy: history.Actor(r)}
	fill(&code, &form)
	if err := model.Create(r, &code); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionCreate, &code, "Discount code create"); err != nil {
		return web.Fail(err)
	}

	return web.Created(code)
}

func Update(r *web.Request) *web.Response {
	code, err := model.FromRoute[models.DiscountCode](r, "discount_code")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateDiscountCode(&code)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}
	if response := check(r, &form, code.ID); response != nil {
		return response
	}
	fill(&code, &form)
	if err := model.Save(r, &code); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &code, "Discount code update"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(code)
}

// Destroy manda el código a la papelera: ya no se puede usar; las cuentas
// que lo usaron conservan su descuento. Responde 204.
func Destroy(r *web.Request) *web.Response {
	code, err := model.FromRoute[models.DiscountCode](r, "discount_code")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteDiscountCode(&code)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, &code, "Discount code delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func fill(code *models.DiscountCode, form *Code) {
	code.Code = billing.NormalizeCode(form.Code)
	code.Kind, code.Value = form.Kind, form.Value
	code.ServiceScope, code.ServiceIDs = scope(form.ServiceScope, form.ServiceIDs)
	code.ProductScope, code.ProductIDs = scope(form.ProductScope, form.ProductIDs)
	code.StartsAt, code.EndsAt = form.StartsAt, form.EndsAt
	code.MaxUses, code.MaxUsesPerUser = form.MaxUses, form.MaxUsesPerUser
	code.UserID = nil
	if form.UserID != nil {
		code.UserID = new(int64(*form.UserID))
	}
	code.Reason, code.Note = form.Reason, catalog.Squish(form.Note)
}

// scope guarda la lista solo con ScopeSome.
func scope(s models.CodeScope, ids []models.ID) (models.CodeScope, db.JSON[[]models.ID]) {
	if s != models.ScopeSome {
		ids = nil
	}
	if ids == nil {
		ids = []models.ID{}
	}

	return s, db.NewJSON(ids)
}

// check completa los alcances que no mandó una app vieja y pide que el
// código aplique a algo, que no exista ya, fechas en orden y, si se asignó, un
// cliente que existe.
func check(r *web.Request, form *Code, except int64) *web.Response {
	taken, err := model.Query[models.DiscountCode]().WhereEq("code", billing.NormalizeCode(form.Code)).
		WhereNe("id", except).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("code", "Ya hay un código igual.")
	}
	if form.ServiceScope == "" {
		form.ServiceScope = models.ScopeAll
		if len(form.ServiceIDs) > 0 {
			form.ServiceScope = models.ScopeSome
		}
	}
	if form.ProductScope == "" {
		form.ProductScope = models.ScopeNone
	}
	if form.ServiceScope == models.ScopeNone && form.ProductScope == models.ScopeNone {
		return web.Invalid("product_scope", "El código tiene que aplicar a algún servicio o producto.")
	}
	if form.StartsAt != nil && form.EndsAt != nil && !form.EndsAt.After(*form.StartsAt) {
		return web.Invalid("ends_at", "Termina después de empezar.")
	}
	if form.UserID != nil {
		exists, err := model.Query[models.User]().WhereEq("id", int64(*form.UserID)).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.Invalid("user_id", "Ese cliente ya no existe.")
		}
	}

	return nil
}
