package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var (
	accounts      = models.Entity[models.Account]()
	promotions    = models.Entity[models.Promotion]()
	discountCodes = models.Entity[models.DiscountCode]()
)

// serves dice si user atiende alguno de los ítems de la cita.
func serves(user *models.User, appointment *models.Appointment) bool {
	for _, item := range appointment.Items {
		if item.EmployeeID == user.ID {
			return true
		}
	}

	return false
}

// ViewAnyAccount deja ver todas las cuentas.
func ViewAnyAccount() auth.Ability[models.User] { return can(permission(accounts, "viewAny")) }

// ViewStaffAccounts deja ver la lista de cuentas del dashboard: todas con el
// permiso; sin él, el personal ve las de las citas que atiende.
func ViewStaffAccounts() auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(user.Employee != nil || user.HasPermission(permission(accounts, "viewAny")))
	})
}

// opened dice si user abrió la cuenta sin cita (vendió en el local).
func opened(user *models.User, account *models.Account) bool {
	return account.CreatedBy != nil && *account.CreatedBy == user.ID
}

// ViewAccount deja ver la cuenta (y la imagen de sus pagos) a su titular, a
// quien atiende la cita o abrió la venta, y a quien ve todas.
func ViewAccount(account *models.Account, appointment *models.Appointment) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		if account.UserID != nil && *account.UserID == user.ID {
			return nil
		}

		return auth.Allow(serves(user, appointment) || opened(user, account) ||
			user.HasPermission(permission(accounts, "viewAny")))
	})
}

// CreateAccount deja vender en el local: abrir una cuenta sin cita.
func CreateAccount() auth.Ability[models.User] { return can(permission(accounts, "create")) }

// FindCustomers deja buscar clientes registrados a quien agenda o vende.
func FindCustomers() auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(user.HasPermission(permission(appointments, "create")) ||
			user.HasPermission(permission(accounts, "create")))
	})
}

// SellOnAccount deja agregar productos a una cuenta y cambiar o quitar los
// vendidos a quien vende y puede cobrarla.
func SellOnAccount(account *models.Account, appointment *models.Appointment) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		if !user.HasPermission(permission(accounts, "create")) && !user.HasPermission(permission(accounts, "update")) {
			return auth.Allow(false)
		}

		return auth.Allow(serves(user, appointment) || opened(user, account) ||
			user.HasPermission(permission(accounts, "update")))
	})
}

// PayOwnAccount deja al titular pagar su cuenta (en línea o con su saldo)
// y usar un código de descuento.
func PayOwnAccount(account *models.Account) auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(account.UserID != nil && *account.UserID == user.ID)
	}
}

// PrepayAppointment deja al titular pagar su cita por adelantado.
func PrepayAppointment(appointment *models.Appointment) auth.Ability[models.User] {
	return ChangeAppointment(appointment)
}

// RecordPayment deja marcar un pago en efectivo (o con el saldo del
// cliente) a quien atiende la cita o a quien edita las cuentas.
func RecordPayment(appointment *models.Appointment) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(serves(user, appointment) || user.HasPermission(permission(accounts, "update")))
	})
}

// UpdateAccount deja agregar conceptos y descuentos con precio libre,
// aplicar códigos, anular y devolver saldo a favor: solo el encargado.
func UpdateAccount() auth.Ability[models.User] { return can(permission(accounts, "update")) }

func ViewAnyPromotion() auth.Ability[models.User] { return can(permission(promotions, "viewAny")) }

func CreatePromotion() auth.Ability[models.User] { return can(permission(promotions, "create")) }

func UpdatePromotion(*models.Promotion) auth.Ability[models.User] {
	return can(permission(promotions, "update"))
}

func DeletePromotion(*models.Promotion) auth.Ability[models.User] {
	return can(permission(promotions, "delete"))
}

func PublishPromotion(*models.Promotion) auth.Ability[models.User] {
	return can(permission(promotions, "publish"))
}

func RestorePromotion() auth.Ability[models.User] { return can(permission(promotions, "restore")) }

func ForceDeletePromotion() auth.Ability[models.User] { return adminOnly() }

func ViewAnyDiscountCode() auth.Ability[models.User] {
	return can(permission(discountCodes, "viewAny"))
}

func CreateDiscountCode() auth.Ability[models.User] { return can(permission(discountCodes, "create")) }

func UpdateDiscountCode(*models.DiscountCode) auth.Ability[models.User] {
	return can(permission(discountCodes, "update"))
}

func DeleteDiscountCode(*models.DiscountCode) auth.Ability[models.User] {
	return can(permission(discountCodes, "delete"))
}

func RestoreDiscountCode() auth.Ability[models.User] {
	return can(permission(discountCodes, "restore"))
}

func ForceDeleteDiscountCode() auth.Ability[models.User] { return adminOnly() }

// ApplyAccountCode deja usar un código en la cuenta a su titular o a quien
// edita las cuentas.
func ApplyAccountCode(account *models.Account, _ *models.Appointment) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		if account.UserID != nil && *account.UserID == user.ID {
			return nil
		}

		return auth.Allow(user.HasPermission(permission(accounts, "update")))
	})
}

// PayOwn es PayOwnAccount con la firma de billing.FromRoute.
func PayOwn(account *models.Account, _ *models.Appointment) auth.Ability[models.User] {
	return PayOwnAccount(account)
}

// RecordAccountPayment deja cobrar la cuenta a quien atiende la cita o abrió
// la venta, y a quien edita las cuentas.
func RecordAccountPayment(account *models.Account, appointment *models.Appointment) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(serves(user, appointment) || opened(user, account) ||
			user.HasPermission(permission(accounts, "update")))
	})
}

// EditAccount es UpdateAccount con la firma de billing.FromRoute.
func EditAccount(*models.Account, *models.Appointment) auth.Ability[models.User] {
	return UpdateAccount()
}
