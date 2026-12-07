// Package closures son los cierres del local: festivos y fechas especiales.
// Ese día el cliente no puede reservar; el personal sí.
package closures

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
	"app/trash"
)

type Closure struct {
	Date date.Date `json:"date"`
	Name string    `json:"name"`
}

func (f *Closure) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

// Index son los cierres de hoy en adelante, por fecha.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyClosure()); err != nil {
		return web.Fail(err)
	}
	closures, err := model.Query[models.Closure]().
		WhereGe("date", date.TodayIn(r, booking.Location)).
		OrderBy("date").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(closures)
}

// Store agrega un cierre. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateClosure()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Closure]()
	if err != nil {
		return web.Fail(err)
	}
	if response := checkDate(r, form.Date, 0); response != nil {
		return response
	}

	closure := models.Closure{Date: form.Date, Name: catalog.Squish(form.Name)}
	if err := model.Create(r, &closure); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionCreate, &closure, "Closure create"); err != nil {
		return web.Fail(err)
	}

	return web.Created(closure)
}

func Update(r *web.Request) *web.Response {
	closure, err := model.FromRoute[models.Closure](r, "closure")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateClosure(&closure)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Closure]()
	if err != nil {
		return web.Fail(err)
	}
	if response := checkDate(r, form.Date, closure.ID); response != nil {
		return response
	}

	closure.Date = form.Date
	closure.Name = catalog.Squish(form.Name)
	if err := model.Save(r, &closure); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &closure, "Closure update"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(closure)
}

// Destroy manda el cierre a la papelera: ese día se puede reservar otra
// vez. Responde 204.
func Destroy(r *web.Request) *web.Response {
	closure, err := model.FromRoute[models.Closure](r, "closure")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteClosure(&closure)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, &closure, "Closure delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// checkDate pide que el día no tenga ya otro cierre.
func checkDate(r *web.Request, day date.Date, except int64) *web.Response {
	taken, err := model.Query[models.Closure]().WhereEq("date", day).WhereNe("id", except).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("date", "Ese día ya está cerrado.")
	}

	return nil
}
