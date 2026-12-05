// Package challenges responde el segundo paso del login: el código que llegó
// por correo o WhatsApp, o el de la app de autenticación, para el challenge
// que dio el primer paso.
package challenges

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/totp"
)

// maxResends son los reenvíos por challenge: cada código nuevo trae sus
// propios intentos, así que sin tope se podría adivinar pidiendo códigos.
const maxResends = 3

const expired = "Tu inicio de sesión venció, vuelve a ingresar tus datos."

var tokenFormat = rule.Regex(models.LinkPattern)

type Answer struct {
	Challenge string `json:"challenge"`
	Code      string `json:"code"`
}

func (f *Answer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Challenge, rule.Required, tokenFormat),
		rule.Field(&f.Code, rule.Required, rule.Regex(`^[0-9]{6}$`)),
	)
}

type Resend struct {
	Challenge string `json:"challenge"`
	// Method cambia de canal; sin él se reenvía por el mismo.
	Method *models.TwoFactorMethod `json:"method"`
}

func (f *Resend) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Challenge, rule.Required, tokenFormat),
		rule.Field(&f.Method, rule.In(models.TwoFactorEmail, models.TwoFactorWhatsApp, models.TwoFactorTOTP)),
	)
}

// Store valida el código e inicia sesión. Admite MaxCodeAttempts intentos;
// agotados hay que pedir otro código o volver al primer paso.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Answer]()
	if err != nil {
		return web.Fail(err)
	}

	challenge, user, res := load(r, form.Challenge)
	if res != nil {
		return res
	}
	if challenge.Data.V.Method == models.TwoFactorTOTP {
		if err := models.CountAttempt(r, challenge); err != nil {
			return web.Fail(err)
		}
		if err := totp.Verify(r, &user, form.Code); err != nil {
			return web.Fail(err)
		}
	} else if _, err := models.ConsumeCode(r, user.ID, models.TokenSecondFactor, form.Code); err != nil {
		return web.Fail(err)
	}
	// Se gasta al final: un código mal escrito no obliga a repetir el primer paso.
	if _, err := models.ConsumeLink(r, models.TokenLoginChallenge, form.Challenge); err != nil {
		return web.Abortf(http.StatusUnauthorized, expired)
	}

	if err := auth.Login(r, &user, challenge.Data.V.Remember); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

// Update reenvía el código sin repetir el primer paso, por el mismo canal o
// por Method. Responde 202 con el challenge y el método.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Resend]()
	if err != nil {
		return web.Fail(err)
	}

	challenge, user, res := load(r, form.Challenge)
	if res != nil {
		return res
	}

	data := challenge.Data.V
	method := data.Method
	if form.Method != nil {
		method = *form.Method
	}
	if data.FirstFactor == accounts.ByWhatsApp && method == models.TwoFactorWhatsApp {
		return web.Abortf(http.StatusUnprocessableEntity, "Ya usaste WhatsApp en el primer paso, elige otro método.")
	}
	if !user.CanUseTwoFactor(method) {
		return web.Abortf(http.StatusUnprocessableEntity, "El método de verificación elegido no está disponible en esta cuenta.")
	}
	if data.Resends >= maxResends {
		return web.Abortf(http.StatusTooManyRequests, "Pediste demasiados códigos, vuelve a iniciar sesión.")
	}

	// Solo cuenta si nadie reenvió en medio: con requests en paralelo no se
	// pasa del tope.
	counted, err := model.Query[models.Token]().
		WhereEq("id", challenge.ID).
		WhereRaw("coalesce((data->>'resends')::int, 0) = ?", data.Resends).
		Update(r, db.Values{"data->method": string(method), "data->resends": data.Resends + 1})
	if err != nil {
		return web.Fail(err)
	}
	if counted == 0 {
		return web.Abortf(http.StatusTooManyRequests, "Pediste demasiados códigos, vuelve a iniciar sesión.")
	}

	if err := accounts.SendSecondFactor(r, &user, method); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"challenge": form.Challenge, "method": method}).WithStatus(http.StatusAccepted)
}

// load busca el challenge vigente y su usuario, que no debe estar borrado.
func load(r *web.Request, plain string) (models.Token, models.User, *web.Response) {
	challenge, err := models.FindLink(r, models.TokenLoginChallenge, plain)
	if err != nil {
		return challenge, models.User{}, web.Abortf(http.StatusUnauthorized, expired)
	}

	user, err := model.Query[models.User]().Find(r, challenge.UserID)
	if db.IsNotFound(err) {
		return challenge, user, web.Abortf(http.StatusUnauthorized, accounts.InvalidCredentials)
	}
	if err != nil {
		return challenge, user, web.Fail(err)
	}

	return challenge, user, nil
}
