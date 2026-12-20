package supply

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/store"
)

// OrderView es un pedido como lo lee la app. Los costos solo van para quien
// ve todos los pedidos.
type OrderView struct {
	models.InternalOrder
	Lines []OrderLineView `json:"lines"`
	// Cost es el gasto: lo entregado menos lo devuelto.
	Cost *int64 `json:"cost"`
}

// OrderLineView agrega lo que hay en la tienda, para aprobar y entregar.
type OrderLineView struct {
	models.InternalLine
	UnitCost   *int64 `json:"unit_cost"`
	StockStore int64  `json:"stock_store"`
}

// OrderViews arma las vistas de orders, con costos si withCosts.
func OrderViews(ctx context.Context, withCosts bool, orders ...models.InternalOrder) ([]OrderView, error) {
	ids := []models.ID{}
	for _, order := range orders {
		for _, line := range order.Lines.V {
			ids = append(ids, line.VariantID)
		}
	}
	stock := map[models.ID]int64{}
	if len(ids) > 0 {
		variants, err := model.Query[models.ProductVariant]().WhereIn("id", int64s(ids)).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, variant := range variants {
			stock[models.ID(variant.ID)] = variant.StockStore
		}
	}

	views := []OrderView{}
	for _, order := range orders {
		view := OrderView{InternalOrder: order, Lines: []OrderLineView{}}
		for _, line := range order.Lines.V {
			lineView := OrderLineView{InternalLine: line, StockStore: stock[line.VariantID]}
			if withCosts {
				lineView.UnitCost = &line.UnitCost
			}
			view.Lines = append(view.Lines, lineView)
		}
		if withCosts {
			view.Cost = new(order.Cost())
		}
		views = append(views, view)
	}

	return views, nil
}

// ContainerView es un envase con lo que ha rendido.
type ContainerView struct {
	models.Container
	UserName string `json:"user_name"`
	// Services son los servicios hechos mientras estuvo abierto: los que lo
	// gastan y, si es de una sola persona, solo los de ella.
	Services int64 `json:"services"`
	// ExpectedServices es lo que debería rendir; 0 = no se sabe.
	ExpectedServices int64 `json:"expected_services"`
	// LowYield: se terminó y rindió mucho menos de lo esperado. Solo lo ve
	// el encargado.
	LowYield bool `json:"low_yield"`
}

// ContainerViews arma las vistas de containers; withYield marca los que
// rindieron poco.
func ContainerViews(ctx context.Context, withYield bool, containers ...models.Container) ([]ContainerView, error) {
	views := []ContainerView{}
	if len(containers) == 0 {
		return views, nil
	}
	ids, users := make([]int64, len(containers)), []int64{}
	for i, container := range containers {
		ids[i] = container.ID
		if container.UserID != nil {
			users = append(users, *container.UserID)
		}
	}
	type yield struct {
		ID       int64
		Expected int64
		Services int64
	}
	yields, err := db.Select[yield](ctx, `select c.id, coalesce(p.expected_services, 0) as expected,
			(select count(*) from appointment_items i
				where i.status = 'completed' and i.ends_at > c.opened_at and i.starts_at < coalesce(c.finished_at, ?)
				and (c.user_id is null or i.employee_id = c.user_id)
				and (jsonb_array_length(coalesce(p.service_ids, '[]')) = 0 or jsonb_exists(p.service_ids, i.service_id::text))
			) as services
		from containers c
		left join product_variants v on v.id = c.variant_id
		left join products p on p.id = v.product_id
		where c.id = any(?)`, date.Now(ctx), ids)
	if err != nil {
		return nil, err
	}
	byID := map[int64]yield{}
	for _, y := range yields {
		byID[y.ID] = y
	}
	names := map[int64]string{}
	if len(users) > 0 {
		found, err := model.Query[models.User]().WhereIn("id", users).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, user := range found {
			names[user.ID] = user.Name
		}
	}
	for _, container := range containers {
		y := byID[container.ID]
		view := ContainerView{Container: container, Services: y.Services, ExpectedServices: y.Expected}
		if container.UserID != nil {
			view.UserName = names[*container.UserID]
		}
		// Menos del 70 % de lo esperado.
		view.LowYield = withYield && container.FinishedAt != nil && y.Services*10 < y.Expected*7
		views = append(views, view)
	}

	return views, nil
}

// Products son los productos de uso interno por nombre, sin costos.
func Products(ctx context.Context) ([]store.View, error) {
	products, err := store.Products().WhereEq("internal_use", true).OrderByRaw("lower(name), id").Get(ctx)
	if err != nil {
		return nil, err
	}
	views := []store.View{}
	for _, product := range products {
		for i := range product.Variants {
			product.Variants[i].AverageCost, product.Variants[i].LastCost = 0, 0
		}
		views = append(views, store.NewView(product))
	}

	return views, nil
}

func int64s(ids []models.ID) []int64 {
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = int64(id)
	}

	return out
}
