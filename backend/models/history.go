package models

import (
	"encoding/json"
	"reflect"
	"time"

	"go.laravel.com/db"
)

// HistoryAction es lo que se hizo con el registro.
type HistoryAction string

const (
	ActionCreate HistoryAction = "create"
	ActionUpdate HistoryAction = "update"
	// ActionDelete es el soft delete: el registro pasó a la papelera.
	ActionDelete  HistoryAction = "delete"
	ActionRestore HistoryAction = "restore"
	// ActionForceDelete es el borrado definitivo desde la papelera.
	ActionForceDelete HistoryAction = "force_delete"
)

// History es una acción de un usuario sobre un registro (ver el paquete
// history). Data es el registro completo tal como lo devuelve la API, sin
// secretos (contraseña, secreto TOTP...).
type History struct {
	ID     int64         `json:"id,string"`
	Action HistoryAction `json:"action"`
	// UserID es quién lo hizo; nil si no había nadie (una tarea programada).
	UserID      *int64                    `json:"user_id,string"`
	Entity      string                    `json:"entity"`
	EntityID    int64                     `json:"entity_id,string"`
	Data        *db.JSON[json.RawMessage] `json:"data"`
	Description *string                   `json:"description"`
	CreatedAt   time.Time                 `json:"created_at"`
}

func (History) TableName() string { return "history" }

// Entity es la tabla del modelo T, la que se guarda en history.entity y
// trash.entity: "services" para Service.
func Entity[T any]() string {
	if named, ok := any(new(T)).(interface{ TableName() string }); ok {
		return named.TableName()
	}

	return db.TableName(reflect.TypeFor[T]().Name())
}

// EntityID es el ID del modelo: todos tienen un campo ID int64.
func EntityID[T any](record *T) int64 {
	return reflect.ValueOf(record).Elem().FieldByName("ID").Int()
}
