package commands

import (
	"context"

	"go.laravel.com/console"

	"app/push"
)

// VAPIDKeys genera las llaves de Web Push para el .env. Cambiarlas deja sin
// avisos a los navegadores ya suscritos hasta que vuelvan a entrar.
type VAPIDKeys struct{}

func (*VAPIDKeys) Name() string        { return "push:vapid-keys" }
func (*VAPIDKeys) Description() string { return "Genera las llaves VAPID de Web Push para el .env" }

func (*VAPIDKeys) Run(ctx context.Context, c *console.Console) error {
	public, private, err := push.GenerateVAPIDKeys()
	if err != nil {
		return err
	}
	c.Line("WEBPUSH_PUBLIC_KEY=" + public)
	c.Line("WEBPUSH_PRIVATE_KEY=" + private)

	return nil
}
