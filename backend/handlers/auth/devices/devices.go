// Package devices lista las sesiones abiertas del usuario (sus dispositivos)
// y cierra una. Lee la tabla sessions: necesita SESSION_DRIVER=database.
package devices

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

// Device es una sesión abierta. ID no es el de la sesión (con él se podría
// usar): es un hash que solo sirve para cerrarla.
type Device struct {
	ID           string    `json:"id"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    *string   `json:"user_agent"`
	LastActivity time.Time `json:"last_activity"`
	// Current marca la sesión de este request.
	Current bool `json:"current"`
}

type session struct {
	ID           string    `db:"id"`
	IPAddress    *string   `db:"ip_address"`
	UserAgent    *string   `db:"user_agent"`
	LastActivity time.Time `db:"last_activity"`
}

// Index lista las sesiones del usuario, la más activa primero.
func Index(r *web.Request) *web.Response {
	sessions, err := of(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	devices := make([]Device, len(sessions))
	for i, s := range sessions {
		devices[i] = Device{
			ID:           publicID(s.ID),
			IPAddress:    s.IPAddress,
			UserAgent:    s.UserAgent,
			LastActivity: s.LastActivity,
			Current:      s.ID == r.Session().ID(),
		}
	}

	return web.JSON(devices)
}

// Destroy cierra la sesión {device} (el id de la lista).
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	sessions, err := of(r, user)
	if err != nil {
		return web.Fail(err)
	}

	for _, s := range sessions {
		if publicID(s.ID) != r.PathValue("device") {
			continue
		}
		if _, err := db.Table("sessions").WhereEq("id", s.ID).WhereEq("user_id", user.ID).Delete(r); err != nil {
			return web.Fail(err)
		}
		return web.NoContent()
	}

	return web.Abortf(http.StatusNotFound, "Esa sesión no existe o ya se cerró.")
}

func of(r *web.Request, user *models.User) ([]session, error) {
	return db.Table("sessions").
		Select("id", "ip_address", "user_agent", "last_activity").
		WhereEq("user_id", user.ID).
		OrderByDesc("last_activity").
		Get[session](r)
}

func publicID(sessionID string) string {
	sum := sha256.Sum256([]byte(sessionID))

	return hex.EncodeToString(sum[:16])
}
