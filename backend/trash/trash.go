// Package trash es el soft delete: el registro se mueve completo a la tabla
// trash (todas sus columnas en JSONB) y sale de su tabla. Desde ahí se
// recupera con su id original o se borra del todo. Borrar del todo exige
// que el registro ya esté en la papelera.
//
//	trash.Send(ctx, &service, "Service delete")   // soft delete
//	trash.Restore(ctx, &item, "Trash restore")    // vuelve a services
//	trash.ForceDelete(ctx, &item, "Trash delete") // se borra del todo
//
// Cada paso queda en el historial (paquete history).
package trash

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/history"
	"app/models"
)

// Entities son las tablas que pueden ir a la papelera. Restore arma el SQL
// con el nombre de la tabla: solo acepta estas.
var Entities = []string{
	models.Entity[models.Service](),
	models.Entity[models.Extra](),
	models.Entity[models.User](),
	models.Entity[models.Closure](),
	models.Entity[models.TimeOff](),
	models.Entity[models.Promotion](),
	models.Entity[models.DiscountCode](),
	models.Entity[models.Product](),
	models.Entity[models.ProductVariant](),
	models.Entity[models.Supplier](),
	models.Entity[models.PurchaseOrder](),
	models.Entity[models.Purchase](),
	models.Entity[models.InternalOrder](),
	models.Entity[models.Container](),
}

// Send mueve record a la papelera y lo borra de su tabla, en una transacción.
// Las filas que dependen de él con on delete cascade (ej. los tokens de un
// usuario) se borran del todo.
func Send[T any](ctx context.Context, record *T, description string) error {
	entity, id := models.Entity[T](), models.EntityID(record)
	actor := history.Actor(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx,
			"insert into trash (entity, entity_id, data, deleted_by, deleted_at) "+
				"select ?, id, to_jsonb(t), ?, ? from "+quote(entity)+" t where id = ?",
			entity, actor, date.Now(ctx), id)
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, record); err != nil {
			return err
		}

		return history.RecordBy(ctx, actor, models.ActionDelete, record, description)
	})
}

// Restore devuelve el registro a su tabla con su id y sus columnas de antes,
// y lo saca de la papelera. Falla con 409 si ya hay otro con un valor único
// igual (ej. alguien se registró con el mismo correo).
func Restore(ctx context.Context, item *models.Trash, description string) error {
	if !slices.Contains(Entities, item.Entity) {
		return web.Errorf(http.StatusUnprocessableEntity, "Este registro no se puede recuperar.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := checkProduct(ctx, item); err != nil {
			return err
		}
		_, err := db.Exec(ctx,
			"insert into "+quote(item.Entity)+" select * from jsonb_populate_record(null::"+quote(item.Entity)+
				", (select data from trash where id = ?))",
			item.ID)
		if db.IsUniqueViolation(err) {
			return web.Errorf(http.StatusConflict, "No se puede recuperar: otro registro ya usa alguno de sus datos únicos.")
		}
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, item); err != nil {
			return err
		}

		return history.RecordEntity(ctx, history.Actor(ctx), models.ActionRestore, item.Entity, item.EntityID,
			item.Data.V, description)
	})
}

// ForceDelete borra el registro de la papelera: ya no se puede recuperar.
func ForceDelete(ctx context.Context, item *models.Trash, description string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, item); err != nil {
			return err
		}
		var err error
		switch item.Entity {
		case models.Entity[models.Product]():
			_, err = model.Query[models.ProductVariant]().WhereEq("product_id", item.EntityID).Delete(ctx)
		case models.Entity[models.Purchase]():
			_, err = model.Query[models.PurchaseLine]().WhereEq("purchase_id", item.EntityID).Delete(ctx)
		}
		if err != nil {
			return err
		}

		return history.RecordEntity(ctx, history.Actor(ctx), models.ActionForceDelete, item.Entity, item.EntityID,
			nil, description)
	})
}

// checkProduct pide que el producto de una variante no esté en la papelera.
func checkProduct(ctx context.Context, item *models.Trash) error {
	if item.Entity != models.Entity[models.ProductVariant]() {
		return nil
	}
	var variant struct {
		ProductID int64 `json:"product_id"`
	}
	if err := json.Unmarshal(item.Data.V, &variant); err != nil {
		return err
	}
	exists, err := model.Query[models.Product]().WhereEq("id", variant.ProductID).Exists(ctx)
	if err == nil && !exists {
		return web.Errorf(http.StatusConflict, "El producto de esta variante no existe: recupéralo primero.")
	}

	return err
}

// Name es el nombre del registro para mostrar en la papelera.
func Name(item *models.Trash) string {
	var data struct {
		Name   string `json:"name"`
		Reason string `json:"reason"`
		Title  string `json:"title"`
		Code   string `json:"code"`
		// De una compra y una orden.
		InvoiceNumber string `json:"invoice_number"`
		SupplierName  string `json:"supplier_name"`
		// De un pedido interno y un envase.
		RequesterName string `json:"requester_name"`
		Description   string `json:"description"`
		Draft         struct {
			Name string `json:"name"`
		} `json:"draft"`
	}
	_ = json.Unmarshal(item.Data.V, &data)
	if data.Name != "" {
		return data.Name
	}
	if data.Title != "" {
		return data.Title
	}
	if data.Code != "" {
		return data.Code
	}
	if data.SupplierName != "" {
		return strings.TrimSpace(data.SupplierName + " " + data.InvoiceNumber)
	}
	if data.Reason != "" {
		return data.Reason
	}
	if data.RequesterName != "" {
		return "Pedido de " + data.RequesterName
	}
	if data.Draft.Name == "" {
		return data.Description
	}

	return data.Draft.Name
}

// quote pone el nombre de la tabla entre comillas dobles; viene de
// models.Entity, nunca del usuario.
func quote(table string) string {
	return `"` + table + `"`
}
