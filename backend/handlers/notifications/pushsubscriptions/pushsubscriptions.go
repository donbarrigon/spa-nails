// Package pushsubscriptions registra los dispositivos que reciben push: el
// token de FCM de la app o la suscripción Web Push del navegador.
package pushsubscriptions

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Subscription es lo que da el dispositivo. Con webpush, Keys trae p256dh y
// auth de PushSubscription.toJSON() del navegador.
type Subscription struct {
	Kind     models.PushKind `json:"kind"`
	Endpoint string          `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Platform string `json:"platform"`
}

func (f *Subscription) Rules() validation.Rules {
	keys := []validation.Rule{rule.Max(200)}
	if f.Kind == models.PushWeb {
		keys = append(keys, rule.Required)
	}

	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.PushFCM, models.PushWeb)),
		rule.Field(&f.Endpoint, rule.Required, rule.Max(1000)),
		rule.Field(&f.Keys.P256dh, keys...),
		rule.Field(&f.Keys.Auth, keys...),
		rule.Field(&f.Platform, rule.Max(20)),
	)
}

// Store registra el dispositivo para el usuario de la sesión. Un token que
// era de otra cuenta (cambió de sesión en el mismo celular) pasa a esta.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Subscription]()
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{
		"user_id":  models.CurrentUser(r).ID,
		"kind":     form.Kind,
		"platform": form.Platform,
		"p256dh":   nil,
		"auth":     nil,
	}
	if form.Kind == models.PushWeb {
		values["p256dh"], values["auth"] = form.Keys.P256dh, form.Keys.Auth
	}
	subscription, _, err := model.UpdateOrCreate[models.PushSubscription](r, db.Values{"endpoint": form.Endpoint}, values)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(subscription)
}

type Unsubscribe struct {
	Endpoint string `json:"endpoint"`
}

func (f *Unsubscribe) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Endpoint, rule.Required, rule.Max(1000)))
}

// Destroy deja de mandarle push a este dispositivo (al cerrar sesión o
// apagar los avisos).
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Unsubscribe]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = db.Table("push_subscriptions").
		WhereEq("endpoint", form.Endpoint).WhereEq("user_id", models.CurrentUser(r).ID).Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
