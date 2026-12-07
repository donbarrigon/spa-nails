package routes

import (
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

// Channels son los canales privados de WebSockets. Cada usuario escucha el
// suyo (users.{id}): ahí le llegan sus mensajes y avisos en vivo.
func Channels(channel *routing.Channels) {
	channel.Private("users.{user}", func(r *web.Request) (bool, error) {
		user := r.User[models.User]()
		if user == nil {
			return false, nil
		}

		return strconv.FormatInt(user.ID, 10) == r.PathValue("user"), nil
	})
}
