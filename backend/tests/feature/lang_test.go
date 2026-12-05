package feature_test

import (
	"net/url"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/tests"
)

type signUp struct {
	Email    string `json:"email"`
	Nickname string `json:"nickname"`
	Age      int    `json:"age"`
}

func (f *signUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Nickname, rule.Required, rule.Max(10)),
		rule.Field(&f.Age, rule.Min(18)),
	)
}

func signUpStore(r *web.Request) *web.Response {
	if _, err := r.Validate[signUp](); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// withLangRoutes agrega rutas que solo existen en estos tests.
func withLangRoutes() laraveltest.Option {
	return laraveltest.OptionFunc(func(t testing.TB, options *laravel.Options) {
		api, webRoutes := options.Routes.API, options.Routes.Web
		options.Routes.API = func(route *routing.Router, cfg *config.Config) {
			api(route, cfg)
			route.Post("/lang/sign-up", signUpStore)
		}
		options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			route.Post("/lang/sign-up", signUpStore)
			route.Middleware(auth.Authenticate{}).Get("/lang/private", func(*web.Request) *web.Response { return web.NoContent() })
			webRoutes(route, cfg)
		}
	})
}

func TestValidationErrorsAreInSpanishInJSON(t *testing.T) {
	client := tests.New(t, withLangRoutes())

	client.PostJSON("/api/lang/sign-up", map[string]any{"nickname": "demasiado-largo", "age": 15}).
		AssertUnprocessable().
		AssertJSONPath("message", "El campo correo electrónico es obligatorio. (y 2 errores más)").
		AssertJSONPath("errors.email", []string{"El campo correo electrónico es obligatorio."}).
		AssertJSONPath("errors.nickname", []string{"El campo nombre de usuario no puede tener más de 10 caracteres."}).
		AssertJSONPath("errors.age", []string{"El campo age debe ser al menos 18."})
}

func TestTypeErrorsAreInSpanish(t *testing.T) {
	client := tests.New(t, withLangRoutes())

	client.PostJSON("/api/lang/sign-up", map[string]any{"email": "ana@example.com", "nickname": "ana", "age": "veinte"}).
		AssertUnprocessable().
		AssertJSONPath("message", "El campo age debe ser un número entero.")
}

func TestFormErrorsInTheSessionAreInSpanish(t *testing.T) {
	client := tests.New(t, withLangRoutes())

	client.WithoutRedirects().
		Post("/lang/sign-up", url.Values{"email": {"no-es-correo"}, "nickname": {"ana"}}).
		AssertRedirect("/").
		AssertInvalidMessage("email", "El campo correo electrónico debe ser un correo electrónico válido.")
}

func TestFrameworkMessagesAreInSpanish(t *testing.T) {
	client := tests.New(t, withLangRoutes())

	client.GetJSON("/lang/private").AssertUnauthorized().AssertJSONPath("message", "No has iniciado sesión.")
	client.GetJSON("/api/no-existe").AssertNotFound().AssertJSONPath("message", "No encontrado")
}
