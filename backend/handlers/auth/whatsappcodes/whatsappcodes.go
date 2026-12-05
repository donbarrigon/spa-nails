// Package whatsappcodes envía el código para entrar con WhatsApp, sin
// contraseña. El código se canjea en whatsappsessions.
package whatsappcodes

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/rules"
)

// Cada pedido envía un WhatsApp: pocos por teléfono y por IP.
var (
	perPhone = rate.Per(3, 15*time.Minute)
	perIP    = rate.Per(10, 15*time.Minute)
)

type SendCode struct {
	// Phone va con código de país, ej. +573001234567.
	Phone    string `json:"phone"`
	Remember bool   `json:"remember"`
}

func (f *SendCode) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Phone, rule.Required, rules.Phone{}),
	)
}

// Store envía el código si hay una cuenta con ese teléfono. Responde 202 con
// el método y los segundos que dura el código, exista o no la cuenta, para no
// revelarlo; el envío va en segundo plano para tardar lo mismo.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SendCode]()
	if err != nil {
		return web.Fail(err)
	}
	phone := rules.NormalizePhone(form.Phone)

	if _, err := rate.Attempt(r, "whatsapp-login:phone:"+phone, perPhone); err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, "whatsapp-login:ip:"+r.IP(), perIP); err != nil {
		return web.Fail(err)
	}

	user, err := models.FindActiveUser(r, phone)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil {
		r.Background(func(ctx context.Context) error {
			return accounts.SendLoginCode(ctx, &user, form.Remember)
		})
	}

	return web.JSON(map[string]any{
		"method":     models.TwoFactorWhatsApp,
		"expires_in": int(accounts.LoginCodeTTL.Seconds()),
	}).WithStatus(http.StatusAccepted)
}
