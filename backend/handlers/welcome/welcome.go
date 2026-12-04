package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return web.View("welcome", map[string]string{"LaravelVersion": laravel.Version})
}
