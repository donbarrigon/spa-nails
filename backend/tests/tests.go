package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",

			"WHATSAPP_PHONE_NUMBER_ID":        "123456",
			"GOOGLE_CLIENT_IDS":               "web-client.apps.googleusercontent.com",
			"WHATSAPP_ACCESS_TOKEN":           "test-token",
			"WHATSAPP_OTP_TEMPLATE":           "codigo_verificacion",
			"WHATSAPP_PHONE_CHANGED_TEMPLATE": "telefono_cambiado",
			"WHATSAPP_NOTICE_TEMPLATE":        "aviso",
			"WHATSAPP_PROMOTION_TEMPLATE":     "promocion",
			"WOMPI_PUBLIC_KEY":                "pub_test_spa",
			"WOMPI_INTEGRITY_SECRET":          "test_integrity_spa",
			"WOMPI_EVENTS_SECRET":             "test_events_spa",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce("permissions", "roles"),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
