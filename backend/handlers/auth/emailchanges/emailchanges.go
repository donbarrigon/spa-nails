// Package emailchanges cambia el correo de la cuenta. El correo nuevo queda en
// pending_email hasta abrir el enlace que le llega, así el correo de la cuenta
// siempre está verificado. Al confirmar se avisa al anterior con un enlace
// para deshacerlo (emailreversals).
package emailchanges

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/policies"
	"app/ui"
)

type Change struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (Change) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")),
	)
}

type Confirm struct {
	Token string `json:"token"`
}

func (f *Confirm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Regex(models.LinkPattern)))
}

// Edit es la página del enlace al correo nuevo (/confirm-email-change?token=).
// No confirma al abrirla: los antivirus de correo abren los enlaces.
func Edit(r *web.Request) *web.Response {
	return web.View("auth.token-link", ui.NewLinkPage(r, ui.LinkPage{
		Page:      ui.Page{Title: "Confirma tu correo nuevo"},
		Intro:     "Confirma que este correo es tuyo para usarlo en tu cuenta.",
		Button:    "Confirmar correo",
		DoneTitle: "Correo actualizado",
		DoneText:  "Tu cuenta ya usa este correo. Te avisamos al correo anterior por si no fuiste tú.",
		Endpoint:  "/api/users/auth/email-change",
		Method:    "PUT",
	}))
}

// Store guarda el correo nuevo como pendiente y le envía el enlace.
// Responde el usuario actualizado.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}
	if form.Email == user.Email {
		return web.Invalid("email", "Este ya es tu correo.")
	}
	if taken, err := emailTaken(r, form.Email, 0); err != nil || taken {
		return conflictOr(err, "Ya hay una cuenta con este correo.")
	}

	if err := model.Update(r, user, db.Values{"pending_email": form.Email}); err != nil {
		return web.Fail(err)
	}
	if err := accounts.SendChangeEmail(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

// Update confirma el cambio con el token del enlace. No pide sesión: el enlace
// se puede abrir en otro dispositivo.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := models.ConsumeLink(r, models.TokenChangeEmail, form.Token)
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Find[models.User](r, token.UserID)
	if err != nil {
		return web.Fail(err)
	}
	newEmail := token.Data.V.Email
	if user.PendingEmail == nil || *user.PendingEmail != newEmail {
		return web.Abortf(http.StatusGone, "El cambio de correo se canceló, pide un enlace nuevo.")
	}
	if taken, err := emailTaken(r, newEmail, user.ID); err != nil || taken {
		return conflictOr(err, "Ya hay una cuenta con este correo.")
	}

	oldEmail, wasVerified := user.Email, user.EmailVerifiedAt != nil
	err = model.Update(r, &user, db.Values{
		"email":             newEmail,
		"email_verified_at": date.Now(r),
		"pending_email":     nil,
	})
	if err != nil {
		return web.Fail(err)
	}

	if wasVerified {
		r.Background(func(ctx context.Context) error {
			return accounts.SendEmailChanged(ctx, &user, oldEmail)
		})
	}

	return web.NoContent()
}

// Destroy descarta el correo pendiente; su enlace deja de servir. Responde el
// usuario actualizado.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := auth.Authorize(r, policies.UpdateUser(user)); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"pending_email": nil}); err != nil {
		return web.Fail(err)
	}
	if err := models.Forget(r, user.ID, models.TokenChangeEmail); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

func emailTaken(ctx context.Context, email string, except int64) (bool, error) {
	return model.Query[models.User]().WhereEq("email", email).WhereNe("id", except).Exists(ctx)
}

func conflictOr(err error, message string) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Abortf(http.StatusConflict, "%s", message)
}
