package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

// restores son las habilidades de recuperar cada tabla de la papelera.
var restores = map[string]func() auth.Ability[models.User]{
	services:        RestoreService,
	extras:          RestoreExtra,
	users:           RestoreUser,
	closures:        RestoreClosure,
	timeOffs:        RestoreTimeOff,
	promotions:      RestorePromotion,
	discountCodes:   RestoreDiscountCode,
	products:        RestoreProduct,
	productVariants: RestoreProduct,
	suppliers:       RestoreSupplier,
	purchaseOrders:  RestorePurchaseOrder,
	purchases:       RestorePurchase,
	internalOrders:  RestoreInternalOrder,
	containers:      RestoreContainer,
}

// forceDeletes son las de borrar del todo; hoy todas son solo del admin.
var forceDeletes = map[string]func() auth.Ability[models.User]{
	services:        ForceDeleteService,
	extras:          ForceDeleteExtra,
	users:           ForceDeleteUser,
	closures:        ForceDeleteClosure,
	timeOffs:        ForceDeleteTimeOff,
	promotions:      ForceDeletePromotion,
	discountCodes:   ForceDeleteDiscountCode,
	products:        ForceDeleteProduct,
	productVariants: ForceDeleteProduct,
	suppliers:       ForceDeleteSupplier,
	purchaseOrders:  ForceDeletePurchaseOrder,
	purchases:       ForceDeletePurchase,
	internalOrders:  ForceDeleteInternalOrder,
	containers:      ForceDeleteContainer,
}

// ViewAnyTrash deja ver la papelera a quien pueda recuperar algo de ella.
func ViewAnyTrash() auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		for entity := range restores {
			if user.HasPermission(permission(entity, "restore")) {
				return nil
			}
		}

		return auth.Deny("No tienes permiso para ver la papelera.")
	})
}

// ViewTrash deja ver los registros de la papelera que el usuario puede
// recuperar.
func ViewTrash(item *models.Trash) auth.Ability[models.User] { return RestoreTrash(item) }

// RestoreTrash es la habilidad Restore de la tabla del registro.
func RestoreTrash(item *models.Trash) auth.Ability[models.User] {
	if restore, ok := restores[item.Entity]; ok {
		return restore()
	}

	return adminOnly()
}

// ForceDeleteTrash es la habilidad ForceDelete de la tabla del registro.
func ForceDeleteTrash(item *models.Trash) auth.Ability[models.User] {
	if forceDelete, ok := forceDeletes[item.Entity]; ok {
		return forceDelete()
	}

	return adminOnly()
}
