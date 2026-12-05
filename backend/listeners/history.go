package listeners

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/model"

	"app/history"
	"app/models"
)

// quietColumns cambian solos al usar la cuenta (iniciar sesión, un código
// TOTP): no son acciones del usuario.
var quietColumns = []string{"remember_token", "totp_last_step", "updated_at"}

// RecordUserCreated guarda en el historial el registro de una cuenta. Sin
// sesión, quien la crea es el mismo usuario.
func RecordUserCreated(ctx context.Context, e model.Created[models.User]) error {
	return history.RecordBy(ctx, userActor(ctx, &e.Model), models.ActionCreate, &e.Model, "User register")
}

// RecordUserUpdated guarda cada cambio de una cuenta, con las columnas que
// cambiaron en la descripción, ej. "User update: email_verified_at". Los
// flujos sin sesión (un enlace del correo, un código) los hace el mismo
// usuario.
func RecordUserUpdated(ctx context.Context, e model.Updated[models.User]) error {
	var columns []string
	for _, change := range e.Changes {
		if !slices.Contains(quietColumns, change.Column) {
			columns = append(columns, change.Column)
		}
	}
	if len(columns) == 0 {
		return nil
	}

	return history.RecordBy(ctx, userActor(ctx, &e.Model), models.ActionUpdate, &e.Model,
		"User update: "+strings.Join(columns, ", "))
}

func userActor(ctx context.Context, user *models.User) *int64 {
	if actor := history.Actor(ctx); actor != nil {
		return actor
	}

	return &user.ID
}
