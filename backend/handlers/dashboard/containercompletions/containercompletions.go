// Package containercompletions termina un envase: sale de las existencias
// del spa.
package containercompletions

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/dashboard/containers"
	"app/models"
	"app/policies"
	"app/supply"
)

func Store(r *web.Request) *web.Response {
	container, err := model.FromRoute[models.Container](r, "container")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateContainer(&container)); err != nil {
		return web.Fail(err)
	}
	if container, err = supply.Finish(r, container.ID); err != nil {
		return web.Fail(err)
	}

	return containers.Respond(r, container, web.JSON)
}
