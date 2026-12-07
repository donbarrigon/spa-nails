// Package wompi recibe los eventos de Wompi (POST /api/webhooks/wompi): sin
// sesión ni CSRF, verificados con la firma del evento.
package wompi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/billing"
	"app/services"
	"app/wompi"
)

// Store aplica el evento al pago de su referencia. Responde 200 (no 204) aunque la
// referencia no sea nuestra (Wompi reintenta todo lo que no sea 200); 401
// si la firma no es de Wompi.
func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		return web.Fail(err)
	}
	transaction, err := services.From(r).Wompi.Verify(body)
	if errors.Is(err, wompi.ErrSignature) {
		slog.WarnContext(r, "wompi: event with an invalid signature")
		return web.Fail(web.Errorf(http.StatusUnauthorized, "Firma inválida."))
	}
	if err != nil {
		return web.Fail(err)
	}
	if transaction == nil {
		return web.JSON(map[string]bool{"ok": true})
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		ours, err := billing.Confirm(ctx, *transaction)
		if err == nil && !ours {
			slog.InfoContext(ctx, "wompi: event for an unknown reference", "reference", transaction.Reference)
		}
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"ok": true})
}
