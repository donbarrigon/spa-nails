// Package promotions son las promociones vigentes: qué descuento le toca a
// cada servicio, qué servicios van primero en el catálogo y cuáles no ha
// visto un usuario.
package promotions

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Published son las promociones publicadas (no borradas).
func Published() *model.Builder[models.Promotion] {
	return model.Query[models.Promotion]().WhereNotNull("published_at")
}

// Active son las promociones publicadas y vigentes ahora, las que terminan
// primero al principio.
type Active struct {
	Now  time.Time
	List []models.Promotion
}

// LoadActive carga las promociones vigentes.
func LoadActive(ctx context.Context) (Active, error) {
	now := date.Now(ctx)
	list, err := Published().WhereLe("starts_at", now).WhereGt("ends_at", now).OrderBy("ends_at").Get(ctx)

	return Active{Now: now, List: list}, err
}

// Best es la promoción que más le descuenta a serviceID de price pesos;
// ok = false si no tiene.
func (a Active) Best(serviceID, price int64) (promotion models.Promotion, discount int64, ok bool) {
	for _, p := range a.List {
		if !p.Applies(serviceID) {
			continue
		}
		if off := p.Discount(price); off > discount {
			promotion, discount, ok = p, off, true
		}
	}

	return promotion, discount, ok
}

// Pinned dice si serviceID está en una promoción que va primero.
func (a Active) Pinned(serviceID int64) bool {
	for _, p := range a.List {
		if p.PinnedUntil != nil && a.Now.Before(*p.PinnedUntil) && p.Applies(serviceID) {
			return true
		}
	}

	return false
}

// Sort pone primero los servicios de promociones fijadas, sin cambiar el
// orden manual entre ellos ni entre los demás.
func (a Active) Sort(services []models.Service) {
	slices.SortStableFunc(services, func(x, y models.Service) int {
		px, py := a.Pinned(x.ID), a.Pinned(y.ID)
		switch {
		case px && !py:
			return -1
		case py && !px:
			return 1
		}

		return 0
	})
}

// Unseen son las vigentes que userID todavía no vio.
func Unseen(ctx context.Context, userID int64) ([]models.Promotion, error) {
	active, err := LoadActive(ctx)
	if err != nil {
		return nil, err
	}
	seen, err := model.Query[models.PromotionView]().WhereEq("user_id", userID).Pluck[int64](ctx, "promotion_id")
	if err != nil {
		return nil, err
	}
	var unseen []models.Promotion
	for _, p := range active.List {
		if !slices.Contains(seen, p.ID) {
			unseen = append(unseen, p)
		}
	}

	return unseen, nil
}

// MarkSeen guarda que userID ya vio las promociones ids.
func MarkSeen(ctx context.Context, userID int64, ids ...int64) error {
	for _, id := range ids {
		_, _, err := model.FirstOrCreate[models.PromotionView](ctx,
			db.Values{"user_id": userID, "promotion_id": id}, nil)
		if err != nil {
			return err
		}
	}

	return nil
}

// View es una promoción como la leen la app y la web.
type View struct {
	models.Promotion
	ImageURL string `json:"image_url"`
	// Active: publicada y vigente ahora.
	Active bool `json:"active"`
}

// Views arma las vistas de list en now.
func Views(list []models.Promotion, now time.Time) []View {
	views := []View{}
	for _, p := range list {
		view := View{Promotion: p, Active: p.ActiveAt(now)}
		if p.Image != nil {
			view.ImageURL = models.PublicURL(*p.Image)
		}
		views = append(views, view)
	}

	return views
}
