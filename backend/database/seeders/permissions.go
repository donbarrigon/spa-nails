package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
)

// permissions crea los permisos que revisan las policies. Si ya existe no lo
// toca: no pisa lo que se cambió a mano.
func permissions(ctx context.Context) error {
	for _, permission := range policies.Permissions {
		_, _, err := model.FirstOrCreate[models.Permission](ctx,
			db.Values{"name": permission.Name},
			db.Values{"description": permission.Description},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
