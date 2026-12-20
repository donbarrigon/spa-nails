// Package promotionpublications publica y quita una promoción: publicada y
// vigente, sus servicios llevan la insignia Promo y el precio tachado, y
// sale en el inicio y en el aviso al entrar. La primera vez se envía a
// quienes aceptaron promociones (promotions.Announce).
package promotionpublications

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/history"
	"app/models"
	"app/policies"
	"app/promotions"
)

func Store(r *web.Request) *web.Response { return publish(r, true) }

func Destroy(r *web.Request) *web.Response { return publish(r, false) }

func publish(r *web.Request, on bool) *web.Response {
	promotion, err := model.FromRoute[models.Promotion](r, "promotion")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PublishPromotion(&promotion)); err != nil {
		return web.Fail(err)
	}
	var at any
	description := "Promotion unpublish"
	if on {
		at, description = date.Now(r), "Promotion publish"
	}
	if err := model.Update(r, &promotion, db.Values{"published_at": at}); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &promotion, description); err != nil {
		return web.Fail(err)
	}
	if on {
		announce, err := promotions.StartAnnouncing(r, &promotion)
		if err != nil {
			return web.Fail(err)
		}
		if announce {
			if _, err := queue.Dispatch(r, promotions.Announce{Promotion: promotion}); err != nil {
				return web.Fail(err)
			}
		}
	}

	return web.JSON(promotions.Views([]models.Promotion{promotion}, date.Now(r))[0])
}
