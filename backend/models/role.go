package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Nombres de los roles que crea el seeder roles.
const (
	// RoleCustomer es el rol que recibe todo usuario al registrarse.
	RoleCustomer = "customer"
	RoleAdmin    = "admin"
)

// Role agrupa permisos. Permissions es la lista de nombres de la tabla
// permissions; "*" da todos.
type Role struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	Permissions db.JSON[[]string] `json:"permissions"`
	Description string            `json:"description"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// FindRole busca un rol por nombre. Si no existe es un error del servidor: el
// rol tiene que estar creado en la base (seeder roles).
func FindRole(ctx context.Context, name string) (Role, error) {
	role, err := model.Query[Role]().WhereEq("name", name).First(ctx)
	if db.IsNotFound(err) {
		return role, fmt.Errorf("role %q not found: run the roles seeder", name)
	}

	return role, err
}
