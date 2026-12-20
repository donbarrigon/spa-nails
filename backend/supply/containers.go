package supply

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/history"
	"app/inventory"
	"app/models"
	"app/purchasing"
	"app/trash"
)

var errFinished = web.Errorf(http.StatusConflict, "Este envase ya se terminó.")

// Open empieza un envase de la variante; userID nil = lo usa todo el spa.
// Sigue contando en las existencias del spa hasta que se termine.
func Open(ctx context.Context, variantID int64, userID *int64) (models.Container, error) {
	var container models.Container
	err := db.Transaction(ctx, func(ctx context.Context) error {
		description, err := purchasing.Describe(ctx, variantID)
		if err != nil {
			return err
		}
		variant, err := lock(ctx, models.ID(variantID), description)
		if err != nil {
			return err
		}
		left, err := unopened(ctx, &variant)
		if err != nil {
			return err
		}
		if left == 0 {
			return web.Errorf(http.StatusConflict, "No quedan sin abrir en el spa: haz un pedido interno.")
		}
		container = models.Container{
			VariantID: variantID, Description: description, UserID: userID, OpenedAt: date.Now(ctx),
		}
		if actor := history.Actor(ctx); actor != nil {
			container.OpenedBy = *actor
		}
		if err := model.Create(ctx, &container); err != nil {
			return err
		}

		return history.Record(ctx, models.ActionCreate, &container, "Container open")
	})

	return container, err
}

// Finish termina el envase: sale una unidad del spa. El gasto ya quedó al
// entregar el pedido.
func Finish(ctx context.Context, id int64) (models.Container, error) {
	var container models.Container
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if container, err = lockOpen(ctx, id); err != nil {
			return err
		}
		variant, err := lock(ctx, models.ID(container.VariantID), container.Description)
		if err != nil {
			return err
		}
		if variant.StockSpa == 0 {
			return web.Errorf(http.StatusConflict, "El inventario dice que en el spa no queda ninguno: corrige el conteo primero.")
		}
		err = inventory.Move(ctx, &variant, models.StockMovement{
			Location: models.StockSpa, Kind: models.StockFinished, Quantity: -1, UnitCost: variant.AverageCost, ContainerID: &container.ID,
		})
		if err != nil {
			return err
		}
		err = model.Update(ctx, &container, db.Values{"finished_at": date.Now(ctx), "finished_by": history.Actor(ctx)})
		if err != nil {
			return err
		}

		return history.Record(ctx, models.ActionUpdate, &container, "Container finish")
	})

	return container, err
}

// Undo manda a la papelera un envase abierto por error: vuelve a contar como
// sin abrir.
func Undo(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		container, err := lockOpen(ctx, id)
		if err != nil {
			return err
		}

		return trash.Send(ctx, &container, "Container undo")
	})
}

func lockOpen(ctx context.Context, id int64) (models.Container, error) {
	container, err := model.Query[models.Container]().LockForUpdate().Find(ctx, id)
	if err == nil && container.FinishedAt != nil {
		err = errFinished
	}

	return container, err
}
