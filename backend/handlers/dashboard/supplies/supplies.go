// Package supplies es lo que el personal necesita para pedir insumos y abrir
// envases: los productos de uso interno con sus existencias y el personal.
package supplies

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/policies"
	"app/supply"
)

// Person es alguien del personal que puede usar un envase.
type Person struct {
	ID   models.ID `json:"id"`
	Name string    `json:"name"`
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewSupplies()); err != nil {
		return web.Fail(err)
	}
	products, err := supply.Products(r)
	if err != nil {
		return web.Fail(err)
	}
	employees, err := booking.Employees().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	staff := []Person{}
	for _, employee := range employees {
		staff = append(staff, Person{ID: models.ID(employee.ID), Name: employee.Name})
	}

	return web.JSON(map[string]any{"products": products, "staff": staff})
}
