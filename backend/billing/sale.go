package billing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/history"
	"app/inventory"
	"app/models"
)

// Open abre una cuenta sin cita para vender en el local, a nombre de un
// cliente registrado (userID) o de quien sea (customerName).
func Open(ctx context.Context, customerName string, userID *int64) (models.Account, error) {
	if userID != nil {
		user, err := model.Query[models.User]().Find(ctx, *userID)
		if err != nil {
			return models.Account{}, err
		}
		customerName = user.Name
	}
	if customerName == "" {
		customerName = "Cliente de mostrador"
	}
	account := models.Account{
		UserID: userID, CustomerName: customerName, Status: models.AccountPending, CreatedBy: history.Actor(ctx),
	}
	if err := model.Create(ctx, &account); err != nil {
		return account, err
	}

	return account, history.Record(ctx, models.ActionCreate, &account, "Account sale")
}

// AddProduct agrega quantity de la variante a la cuenta. No aparta nada: lo
// vendido sale de la tienda cuando la cuenta queda pagada (takeStock), y lo
// gana quien pague primero. Si ya está en la cuenta al mismo precio e IVA,
// suma a su línea.
func AddProduct(ctx context.Context, account *models.Account, variantID int64, quantity int) error {
	if quantity <= 0 || quantity > inventory.MaxQuantity {
		return invalid("quantity", "La cantidad no es válida.")
	}
	if err := lockAccount(ctx, account); err != nil {
		return err
	}
	variant, err := inventory.Lock(ctx, variantID)
	if err != nil {
		return err
	}
	product, err := model.Query[models.Product]().Find(ctx, variant.ProductID)
	if err != nil {
		return err
	}
	if !product.ForSale {
		return web.Errorf(http.StatusConflict, "Este producto es de uso interno: no se vende.")
	}

	enabled, err := TaxEnabled(ctx)
	if err != nil {
		return err
	}
	rate := 0
	if enabled {
		rate = product.TaxRate
	}

	line, err := model.Query[models.AccountLine]().WhereEq("account_id", account.ID).WhereEq("kind", models.LineProduct).
		WhereEq("variant_id", variant.ID).WhereEq("unit_price", variant.Price).WhereEq("tax_rate", rate).First(ctx)
	if err == nil {
		return setQuantity(ctx, account, &line, &variant, line.Quantity+quantity)
	}
	if !db.IsNotFound(err) {
		return err
	}
	if err := available(&variant, quantity); err != nil {
		return err
	}

	description := product.Name
	if variant.Name != "" {
		description += " · " + variant.Name
	}
	line = models.AccountLine{
		AccountID: account.ID, Kind: models.LineProduct, Description: description, UnitPrice: variant.Price,
		Quantity: quantity, VariantID: &variant.ID, UnitCost: variant.AverageCost, TaxRate: rate,
		CreatedBy: history.Actor(ctx), Position: 8000,
	}
	line.TaxAmount = models.IncludedTax(line.Amount(), line.TaxRate)
	if err := model.Create(ctx, &line); err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionCreate, &line, "Account line product"); err != nil {
		return err
	}

	return resync(ctx, account)
}

// SetQuantity cambia cuánto se vende de una línea de producto: lo que ya
// había salido de la tienda y se quita vuelve a ella; 0 la quita de la
// cuenta.
func SetQuantity(ctx context.Context, account *models.Account, line *models.AccountLine, quantity int) error {
	if line.Kind != models.LineProduct || line.VariantID == nil {
		return web.Errorf(http.StatusConflict, "Solo se cambia la cantidad de un producto.")
	}
	if quantity < 0 || quantity > inventory.MaxQuantity {
		return invalid("quantity", "La cantidad no es válida.")
	}
	if err := lockAccount(ctx, account); err != nil {
		return err
	}
	variant, err := inventory.Lock(ctx, *line.VariantID)
	if db.IsNotFound(err) && quantity == 0 {
		// El producto se borró: no hay a dónde devolverlo.
		return removeProduct(ctx, account, line)
	}
	if err != nil {
		return err
	}

	return setQuantity(ctx, account, line, &variant, quantity)
}

func setQuantity(ctx context.Context, account *models.Account, line *models.AccountLine, variant *models.ProductVariant, quantity int) error {
	if quantity > line.Quantity {
		if err := available(variant, quantity-line.StockOut); err != nil {
			return err
		}
	}
	stockOut := min(line.StockOut, quantity)
	if err := moveStock(ctx, account, variant, line, stockOut-line.StockOut); err != nil {
		return err
	}
	if quantity == 0 {
		return removeProduct(ctx, account, line)
	}
	err := model.Update(ctx, line, db.Values{
		"quantity": quantity, "stock_out": stockOut,
		"tax_amount": models.IncludedTax(line.UnitPrice*int64(quantity), line.TaxRate),
	})
	if err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionUpdate, line, "Account line quantity"); err != nil {
		return err
	}

	return resync(ctx, account)
}

func removeProduct(ctx context.Context, account *models.Account, line *models.AccountLine) error {
	if err := model.Delete(ctx, line); err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionDelete, line, "Account line delete"); err != nil {
		return err
	}

	return resync(ctx, account)
}

// resync rehace el descuento del código, que también sale de los
// productos, y recalcula.
func resync(ctx context.Context, account *models.Account) error {
	appointment, err := appointmentOf(ctx, account.AppointmentID)
	if err != nil {
		return err
	}

	return Sync(ctx, account, &appointment)
}

// available pide que en la tienda haya quantity de variant ahora mismo.
func available(variant *models.ProductVariant, quantity int) error {
	if int64(quantity) > variant.StockStore {
		return web.Errorf(http.StatusConflict, "%s", fmt.Sprintf("Solo quedan %d en la tienda.", variant.StockStore))
	}

	return nil
}

// moveStock saca sold unidades de la tienda por la línea (negativo: las
// devuelve al costo con que salieron).
func moveStock(ctx context.Context, account *models.Account, variant *models.ProductVariant, line *models.AccountLine, sold int) error {
	movement := models.StockMovement{
		Location: models.StockStore, Kind: models.StockSale, Quantity: -int64(sold), UnitCost: line.UnitCost,
		AccountID: &account.ID, Reason: fmt.Sprintf("Cuenta #%d", account.ID),
	}
	if sold < 0 {
		movement.Kind = models.StockSaleReturn
	}

	return inventory.Move(ctx, variant, movement)
}

// takeStock saca de la tienda lo que falta por salir de los productos de la
// cuenta pagada. strict (cobro en el local) falla si ya no queda; si no
// (pago en línea ya hecho), saca lo que haya y lo demás queda faltando.
func takeStock(ctx context.Context, account *models.Account, strict bool) error {
	lines, err := pendingStock(ctx, account.ID)
	if err != nil {
		return err
	}
	for _, line := range lines {
		variant, err := inventory.Lock(ctx, *line.VariantID)
		if db.IsNotFound(err) {
			if strict {
				return web.Errorf(http.StatusConflict, "%s", fmt.Sprintf("%s ya no existe en la tienda: quítalo de la cuenta para cobrar.", line.Description))
			}
			continue
		}
		if err != nil {
			return err
		}
		need := line.Quantity - line.StockOut
		take := min(int64(need), max(variant.StockStore, 0))
		if strict && take < int64(need) {
			return web.Errorf(http.StatusConflict, "%s", fmt.Sprintf(
				"Ya no queda suficiente de %s: hay %d en la tienda. Cambia la cantidad para cobrar.", line.Description, variant.StockStore))
		}
		if take == 0 {
			continue
		}
		values := db.Values{"stock_out": line.StockOut + int(take)}
		if line.StockOut == 0 {
			// Sale al costo de ahora, no al de cuando se agregó.
			line.UnitCost = variant.AverageCost
			values["unit_cost"] = variant.AverageCost
		}
		if err := moveStock(ctx, account, &variant, &line, int(take)); err != nil {
			return err
		}
		if err := model.Update(ctx, &line, values); err != nil {
			return err
		}
	}

	return nil
}

// pendingStock son las líneas de producto a las que les falta salir de la
// tienda, en orden de variante (el orden de los bloqueos).
func pendingStock(ctx context.Context, accountID int64) ([]models.AccountLine, error) {
	return model.Query[models.AccountLine]().WhereEq("account_id", accountID).WhereEq("kind", models.LineProduct).
		WhereNotNull("variant_id").WhereRaw("stock_out < quantity").OrderBy("variant_id").Get(ctx)
}

// CheckStock pide que en la tienda quede lo que falta por salir de la
// cuenta, antes de abrir un pago en línea.
func CheckStock(ctx context.Context, account *models.Account) error {
	lines, err := pendingStock(ctx, account.ID)
	if err != nil {
		return err
	}
	for _, line := range lines {
		variant, err := model.Query[models.ProductVariant]().Find(ctx, *line.VariantID)
		if db.IsNotFound(err) {
			return web.Errorf(http.StatusConflict, "%s", fmt.Sprintf("%s ya no está en la tienda.", line.Description))
		}
		if err != nil {
			return err
		}
		if int64(line.Quantity-line.StockOut) > variant.StockStore {
			return web.Errorf(http.StatusConflict, "%s", fmt.Sprintf(
				"Ya no queda suficiente de %s: hay %d en la tienda.", line.Description, variant.StockStore))
		}
	}

	return nil
}

// TakeMissing vuelve a sacar de la tienda lo que faltó al pagar en línea,
// cuando ya llegó. Saca lo que haya.
func TakeMissing(ctx context.Context, account *models.Account) error {
	if err := lockAccount(ctx, account); err != nil {
		return err
	}
	if account.Status != models.AccountPaid {
		return web.Errorf(http.StatusConflict, "Los productos salen de la tienda cuando la cuenta queda pagada.")
	}
	if err := takeStock(ctx, account, false); err != nil {
		return err
	}

	return history.Record(ctx, models.ActionUpdate, account, "Account stock taken")
}

// markReturns deja por revisar lo que ya había salido de la tienda en una
// cuenta que se anula: el encargado dice después si volvió.
func markReturns(ctx context.Context, account *models.Account) error {
	_, err := model.Query[models.AccountLine]().WhereEq("account_id", account.ID).WhereEq("kind", models.LineProduct).
		WhereGt("stock_out", 0).Update(ctx, db.Values{"return_status": models.ReturnPending})

	return err
}

// ReviewReturn dice si lo vendido en la línea de una cuenta anulada volvió a
// la tienda (entra de nuevo, al costo con que salió) o no.
func ReviewReturn(ctx context.Context, account *models.Account, line *models.AccountLine, returned bool) error {
	fresh, err := model.Query[models.AccountLine]().LockForUpdate().Find(ctx, line.ID)
	if err != nil {
		return err
	}
	*line = fresh
	if account.Status != models.AccountVoid || line.ReturnStatus == nil || *line.ReturnStatus != models.ReturnPending {
		return web.Errorf(http.StatusConflict, "Este producto no está por revisar.")
	}
	status := models.ReturnKept
	if returned {
		status = models.ReturnReturned
		if line.VariantID == nil {
			return web.Errorf(http.StatusConflict, "Este producto se borró: no puede volver a la tienda.")
		}
		variant, err := inventory.Lock(ctx, *line.VariantID)
		if db.IsNotFound(err) {
			return web.Errorf(http.StatusConflict, "Este producto se borró: no puede volver a la tienda.")
		}
		if err != nil {
			return err
		}
		err = inventory.Move(ctx, &variant, models.StockMovement{
			Location: models.StockStore, Kind: models.StockSaleReturn, Quantity: int64(line.StockOut),
			UnitCost: line.UnitCost, AccountID: &account.ID, Reason: fmt.Sprintf("Cuenta #%d anulada", account.ID),
		})
		if err != nil {
			return err
		}
	}
	if err := model.Update(ctx, line, db.Values{"return_status": status}); err != nil {
		return err
	}

	return history.Record(ctx, models.ActionUpdate, line, "Account line return "+string(status))
}

// lockAccount bloquea la cuenta hasta el commit y la lee de nuevo: dos
// cambios a la vez no venden dos veces ni venden en una cuenta anulada.
func lockAccount(ctx context.Context, account *models.Account) error {
	fresh, err := model.Query[models.Account]().LockForUpdate().Find(ctx, account.ID)
	if err != nil {
		return err
	}
	*account = fresh
	if account.Status == models.AccountVoid {
		return ErrVoid
	}

	return nil
}

// TaxEnabled dice si el IVA está encendido en la configuración (clave
// booking, que edita el paquete booking).
func TaxEnabled(ctx context.Context) (bool, error) {
	stored, err := model.Query[models.Setting]().WhereEq("key", "booking").First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var settings struct {
		TaxEnabled bool `json:"tax_enabled"`
	}
	if err := json.Unmarshal(stored.Value.V, &settings); err != nil {
		return false, err
	}

	return settings.TaxEnabled, nil
}

// serviceRates es la tarifa de IVA de cada servicio de items (vacío con el
// IVA apagado): la publicada o, si nunca se publicó, la del borrador.
func serviceRates(ctx context.Context, items []models.AppointmentItem) (map[int64]int, error) {
	rates := map[int64]int{}
	enabled, err := TaxEnabled(ctx)
	if err != nil || !enabled || len(items) == 0 {
		return rates, err
	}
	ids := []int64{}
	for _, item := range items {
		ids = append(ids, item.ServiceID)
	}
	all, err := model.Query[models.Service]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, service := range all {
		rates[service.ID] = service.Draft.V.TaxRate
		if service.Published != nil {
			rates[service.ID] = service.Published.V.TaxRate
		}
	}

	return rates, nil
}
