package migrations

import (
	"context"

	"go.laravel.com/db"
)

// grantConversationPermissions les da los permisos del chat a los roles del
// personal que ya existían (el seeder no toca un rol que ya está) y a sus
// usuarios, que guardan una copia de los permisos del rol.
func grantConversationPermissions(ctx context.Context) error {
	grants := map[string][]string{
		"manicurist": {"conversations.viewAny"},
		"manager":    {"conversations.viewAny", "conversations.create", "conversations.update"},
	}
	for role, permissions := range grants {
		for _, permission := range permissions {
			_, err := db.Exec(ctx, `update roles set permissions = permissions || to_jsonb(?::text)
				where name = ? and not jsonb_exists(permissions, ?)`, permission, role, permission)
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `update users set permissions = permissions || to_jsonb(?::text)
				where jsonb_exists(roles, ?) and not jsonb_exists(permissions, ?)`, permission, role, permission)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
