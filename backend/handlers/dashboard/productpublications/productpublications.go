// Package productpublications publica y quita un producto de la tienda.
package productpublications

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/history"
	"app/models"
	"app/policies"
	"app/store"
)

func Store(r *web.Request) *web.Response { return publish(r, true) }

func Destroy(r *web.Request) *web.Response { return publish(r, false) }

func publish(r *web.Request, on bool) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PublishProduct(&product)); err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if product, err = store.Lock(ctx, product.ID); err != nil {
			return err
		}
		var at any
		description := "Product unpublish"
		if on {
			if reason := store.Publishable(&product); reason != "" {
				return web.Errorf(422, "%s", reason)
			}
			at, description = date.Now(ctx), "Product publish"
		}
		if err := model.Update(ctx, &product, db.Values{"published_at": at}); err != nil {
			return err
		}

		return history.Record(ctx, models.ActionUpdate, &product, description)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(store.NewView(product))
}
