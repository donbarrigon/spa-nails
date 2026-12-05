// Package images guarda y quita las imágenes del perfil (avatar y banner) en
// el disco público. Lo usan los handlers avatars y banners.
package images

import (
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// Types son los tipos que se aceptan: JPG, PNG o WebP.
var Types = []string{"jpg", "png", "webp"}

// Replace guarda file en {column}s/ y lo deja en la columna column ("avatar"
// o "banner") del usuario. El archivo anterior se borra al final, así un
// fallo en el medio nunca deja al usuario apuntando a un archivo borrado.
func Replace(r *web.Request, user *models.User, column string, file *web.Upload) error {
	old := current(user, column)
	path, err := file.Store(r, storage.Use("public"), column+"s")
	if err != nil {
		return err
	}
	if err := model.Update(r, user, db.Values{column: path}); err != nil {
		_ = storage.Use("public").Delete(r, path)
		return err
	}
	deleteOld(r, old)

	return nil
}

// Remove quita la imagen de la columna column.
func Remove(r *web.Request, user *models.User, column string) error {
	old := current(user, column)
	if err := model.Update(r, user, db.Values{column: ""}); err != nil {
		return err
	}
	deleteOld(r, old)

	return nil
}

func current(user *models.User, column string) string {
	if column == "avatar" {
		return user.Avatar
	}

	return user.Banner
}

// deleteOld borra la imagen anterior. Si falla solo queda en el log: la nueva
// ya está guardada.
func deleteOld(r *web.Request, old string) {
	if old == "" {
		return
	}
	if err := storage.Use("public").Delete(r, old); err != nil {
		slog.WarnContext(r, "profile: could not delete the previous image", "path", old, "error", err)
	}
}
