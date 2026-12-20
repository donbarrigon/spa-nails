package purchasing

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// View es una compra como la lee la app.
type View struct {
	models.Purchase
	// FileURL descarga la foto o el PDF de la factura, con la sesión.
	FileURL    string     `json:"file_url"`
	HolderName string     `json:"holder_name"`
	Lines      []LineView `json:"lines"`
	// Total es la suma de las líneas.
	Total int64 `json:"total"`
}

// LineView agrega el último costo con que se compró, para avisar si cambió.
type LineView struct {
	models.PurchaseLine
	LastCost int64 `json:"last_cost"`
}

// Views arma las vistas de purchases.
func Views(ctx context.Context, purchases ...models.Purchase) ([]View, error) {
	var holders, variants []int64
	for _, p := range purchases {
		holders = append(holders, p.HolderID)
		for _, line := range p.Lines {
			variants = append(variants, line.VariantID)
		}
	}
	names, costs := map[int64]string{}, map[int64]int64{}
	if len(holders) > 0 {
		users, err := model.Query[models.User]().WhereIn("id", holders).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, user := range users {
			names[user.ID] = user.Name
		}
	}
	if len(variants) > 0 {
		found, err := model.Query[models.ProductVariant]().WhereIn("id", variants).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, variant := range found {
			costs[variant.ID] = variant.LastCost
		}
	}

	views := []View{}
	for _, p := range purchases {
		view := View{Purchase: p, HolderName: names[p.HolderID], Lines: []LineView{}}
		if p.File != nil {
			view.FileURL = fmt.Sprintf("/api/admin/purchases/%d/file", p.ID)
		}
		for _, line := range p.Lines {
			view.Total += line.Quantity * line.UnitCost
			view.Lines = append(view.Lines, LineView{PurchaseLine: line, LastCost: costs[line.VariantID]})
		}
		views = append(views, view)
	}

	return views, nil
}

// OrderView es una orden con lo que ya llegó de cada producto.
type OrderView struct {
	models.PurchaseOrder
	Lines []OrderLineView `json:"lines"`
	// Complete: ya llegó todo lo pedido.
	Complete bool `json:"complete"`
}

type OrderLineView struct {
	models.OrderLine
	Received int64 `json:"received"`
}

// OrderViews arma las vistas de orders.
func OrderViews(ctx context.Context, orders ...models.PurchaseOrder) ([]OrderView, error) {
	views := []OrderView{}
	if len(orders) == 0 {
		return views, nil
	}
	ids := make([]int64, len(orders))
	for i, order := range orders {
		ids[i] = order.ID
	}
	purchases, err := model.Query[models.Purchase]().With("lines").WhereIn("purchase_order_id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	received := map[[2]int64]int64{}
	for _, p := range purchases {
		for _, line := range p.Lines {
			received[[2]int64{*p.PurchaseOrderID, line.VariantID}] += line.AppliedQuantity
		}
	}
	for _, order := range orders {
		view := OrderView{PurchaseOrder: order, Lines: []OrderLineView{}, Complete: true}
		for _, line := range order.Lines.V {
			got := received[[2]int64{order.ID, int64(line.VariantID)}]
			view.Lines = append(view.Lines, OrderLineView{OrderLine: line, Received: got})
			view.Complete = view.Complete && got >= line.Quantity
		}
		views = append(views, view)
	}

	return views, nil
}

// SupplierOf es el proveedor id; ok = false si no existe.
func SupplierOf(ctx context.Context, id int64) (supplier models.Supplier, ok bool, err error) {
	supplier, err = model.Find[models.Supplier](ctx, id)
	if db.IsNotFound(err) {
		return supplier, false, nil
	}

	return supplier, err == nil, err
}
