// Package history registra lo que hace cada usuario: quién, qué acción, sobre
// qué registro y cómo quedó (el registro completo en JSONB).
//
//	history.Record(ctx, models.ActionUpdate, &service, "Service publish")
//	history.RecordBy(ctx, &user.ID, models.ActionUpdate, &user, "User verify email")
//
// Se registra en el mismo ctx de la escritura: dentro de una transacción, la
// acción y su historial se guardan o se deshacen juntos.
package history

import (
	"context"
	"encoding/json"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Record registra la acción del usuario de la sesión.
func Record[T any](ctx context.Context, action models.HistoryAction, record *T, description string) error {
	return RecordBy(ctx, Actor(ctx), action, record, description)
}

// RecordBy registra la acción de userID, para los flujos sin sesión (un
// enlace del correo, un código de WhatsApp).
func RecordBy[T any](ctx context.Context, userID *int64, action models.HistoryAction, record *T, description string) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}

	return RecordEntity(ctx, userID, action, models.Entity[T](), models.EntityID(record), data, description)
}

// RecordEntity registra una acción sobre un registro que no está cargado
// como modelo, ej. el que vuelve de la papelera.
func RecordEntity(ctx context.Context, userID *int64, action models.HistoryAction, entity string, id int64, data json.RawMessage, description string) error {
	entry := models.History{
		Action:    action,
		UserID:    userID,
		Entity:    entity,
		EntityID:  id,
		CreatedAt: date.Now(ctx),
	}
	if data != nil {
		entry.Data = new(db.NewJSON(data))
	}
	if description != "" {
		entry.Description = &description
	}

	return model.Create(ctx, &entry)
}

// Actor es el ID del usuario de la sesión; nil sin sesión o fuera de un
// request (un seeder, una tarea programada).
func Actor(ctx context.Context) *int64 {
	id, err := strconv.ParseInt(auth.ID(ctx), 10, 64)
	if err != nil {
		return nil
	}

	return &id
}
