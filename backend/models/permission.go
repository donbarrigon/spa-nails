package models

import "time"

// AllPermissions es el comodín que da todos los permisos a un rol o usuario.
const AllPermissions = "*"

// Permission es un permiso que se puede dar a un rol, ej. catalog.manage.
// Los roles y los usuarios guardan su nombre, que es único.
type Permission struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
