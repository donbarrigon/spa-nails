package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var (
	products = models.Entity[models.Product]()
	// Las variantes usan los permisos de su producto.
	productVariants = models.Entity[models.ProductVariant]()
)

func ViewAnyProduct() auth.Ability[models.User] { return can(permission(products, "viewAny")) }

func CreateProduct() auth.Ability[models.User] { return can(permission(products, "create")) }

func UpdateProduct(*models.Product) auth.Ability[models.User] {
	return can(permission(products, "update"))
}

func DeleteProduct(*models.Product) auth.Ability[models.User] {
	return can(permission(products, "delete"))
}

func PublishProduct(*models.Product) auth.Ability[models.User] {
	return can(permission(products, "publish"))
}

func RestoreProduct() auth.Ability[models.User] { return can(permission(products, "restore")) }

func ForceDeleteProduct() auth.Ability[models.User] { return adminOnly() }
