package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/appointments"
	"app/handlers/auth/emailchanges"
	"app/handlers/auth/emailreversals"
	"app/handlers/auth/emailverifications"
	"app/handlers/auth/passwordresets"
	"app/handlers/auth/phonereversals"
	"app/handlers/auth/registrations"
	"app/handlers/auth/sessions"
	"app/handlers/billing/accounts"
	"app/handlers/billing/paymentreceipts"
	"app/handlers/catalog/services"
	"app/handlers/home"
	"app/handlers/inboxpages"
	"app/handlers/profile/preferences"
	"app/handlers/profile/profiles"
	"app/handlers/profile/security"
	"app/handlers/promotions/promotionunsubscriptions"
)

// Web son las páginas HTML. Los formularios los envía el JS (../web) a la API.
// Las rutas de los enlaces de los correos y de WhatsApp (/verify-email,
// /reset-password, /confirm-email-change, /revert-email y /revert-phone) no
// pueden cambiar: hay enlaces ya enviados y plantillas aprobadas en Meta.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")

	guests := route.Middleware(auth.RedirectIfAuthenticated{})
	guests.Get("/login", sessions.Create).Name("login")
	guests.Get("/register", registrations.Create).Name("register")

	route.Get("/forgot-password", passwordresets.Create).Name("password-reset.create")
	route.Get("/reset-password", passwordresets.Edit).Name("password-reset.edit")
	route.Get("/verify-email", emailverifications.Show).Name("email-verification.show")
	route.Get("/confirm-email-change", emailchanges.Edit).Name("email-change.edit")
	route.Get("/revert-email", emailreversals.Create).Name("email-reversal.create")
	route.Get("/revert-phone", phonereversals.Create).Name("phone-reversal.create")
	// Enlace firmado del correo de una promoción: tampoco puede cambiar.
	route.Get("/promotions/unsubscribe/{user}", promotionunsubscriptions.Show).
		Name("promotions.unsubscribe").
		Middleware(middleware.ValidateSignature{})

	route.Get("/services", services.Index).Name("services.index")
	route.Get("/services/{service}", services.Show).Name("services.show")

	route.Prefix("/appointments").Name("appointments.").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", appointments.Index).Name("index")
		route.Get("/create", appointments.Create).Name("create")
		route.Get("/{appointment}", appointments.Show).Name("show")
	})

	route.Prefix("/accounts").Name("accounts.").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", accounts.Index).Name("index")
		route.Get("/{account}", accounts.Show).Name("show")
		route.Get("/{account}/payments/{payment}/receipt", paymentreceipts.Show).Name("payments.receipt")
	})

	inbox := route.Middleware(auth.Authenticate{})
	inbox.Get("/messages", inboxpages.Index).Name("messages.index")
	inbox.Get("/messages/{conversation}", inboxpages.Show).Name("messages.show")
	inbox.Get("/notifications", inboxpages.Notifications).Name("notifications.index")
	inbox.Get("/agenda/appointments/{appointment}", inboxpages.StaffScreen).Name("agenda.appointment")
	inbox.Get("/supplies", inboxpages.StaffScreen).Name("supplies")

	route.Prefix("/profile").Name("profile.").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", profiles.Show).Name("show")
		route.Get("/account", security.Show).Name("account")
		route.Get("/personal", profiles.Edit).Name("edit")
		route.Get("/preferences", preferences.Edit).Name("preferences")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
