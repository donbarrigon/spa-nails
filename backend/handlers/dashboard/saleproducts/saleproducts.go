// Package saleproducts son los productos que se venden en el local, con sus
// variantes, precios y existencias de la tienda, sin costos. La app busca en
// ellos por nombre, marca, descripción o código de barras.
package saleproducts

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
	"app/store"
)

// Index son los productos de venta por nombre, también los borradores: en
// el local se vende lo que hay aunque no esté publicado.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateAccount()); err != nil {
		return web.Fail(err)
	}
	products, err := store.Products().WhereEq("for_sale", true).OrderByRaw("lower(name), id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views := []store.View{}
	for _, product := range products {
		for i := range product.Variants {
			product.Variants[i].AverageCost, product.Variants[i].LastCost = 0, 0
		}
		views = append(views, store.NewView(product))
	}

	return web.JSON(views)
}
