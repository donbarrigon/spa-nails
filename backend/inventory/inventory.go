// Package inventory son las existencias: solo cambian con un movimiento
// (Move), que dice cuánto, por qué y quién. Viven en la variante, por
// ubicación, junto a su costo promedio.
package inventory

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/history"
	"app/models"
)

// MaxQuantity es la mayor cantidad que se acepta de un producto.
const MaxQuantity = 100_000

// Lock es la variante bloqueada hasta el commit.
func Lock(ctx context.Context, variantID int64) (models.ProductVariant, error) {
	return model.Query[models.ProductVariant]().WhereEq("id", variantID).LockForUpdate().First(ctx)
}

// Stock es lo que hay de variant en location.
func Stock(variant *models.ProductVariant, location models.StockLocation) int64 {
	if location == models.StockSpa {
		return variant.StockSpa
	}

	return variant.StockStore
}

// Move aplica el movimiento a variant, que ya está bloqueada (Lock), y lo
// guarda. Falla con 409 si no hay tantas existencias. Cantidad 0 no hace
// nada.
func Move(ctx context.Context, variant *models.ProductVariant, movement models.StockMovement) error {
	if movement.Quantity == 0 {
		return nil
	}
	stock := Stock(variant, movement.Location)
	balance := stock + movement.Quantity
	if balance < 0 {
		return web.Errorf(http.StatusConflict, "%s", fmt.Sprintf("Solo quedan %d en existencia.", stock))
	}
	if err := model.Update(ctx, variant, db.Values{"stock_" + string(movement.Location): balance}); err != nil {
		return err
	}
	movement.VariantID, movement.Balance, movement.CreatedBy = variant.ID, balance, history.Actor(ctx)

	return model.Create(ctx, &movement)
}

// AverageCost es el costo promedio de variant después de que su valor cambie
// en value pesos y sus existencias en quantity. Si ya no queda de qué
// promediar, es cost.
func AverageCost(variant *models.ProductVariant, quantity, value, cost int64) int64 {
	before := variant.StockStore + variant.StockSpa
	stock, total := before+quantity, before*variant.AverageCost+value
	// Lo que se tenía sin costo (contado al empezar) no baja el promedio.
	if variant.AverageCost == 0 {
		return cost
	}
	if stock <= 0 || total <= 0 {
		return cost
	}

	return (total + stock/2) / stock
}
