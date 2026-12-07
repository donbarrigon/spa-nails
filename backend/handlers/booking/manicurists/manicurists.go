// Package manicurists es el personal que el cliente puede elegir al
// reservar, con lo que sabe hacer. No pide sesión.
package manicurists

import (
	"go.laravel.com/web"

	"app/booking"
	"app/models"
)

// Manicurist es lo público de un empleado: nombre, foto y habilidades.
type Manicurist struct {
	ID         models.ID   `json:"id"`
	Name       string      `json:"name"`
	Avatar     string      `json:"avatar"`
	ServiceIDs []models.ID `json:"service_ids"`
	ExtraIDs   []models.ID `json:"extra_ids"`
}

// Index es el personal que hace al menos un servicio, por nombre.
func Index(r *web.Request) *web.Response {
	employees, err := booking.Employees().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	out := []Manicurist{}
	for _, employee := range employees {
		skills := employee.Employee.V.Skills
		if len(skills.ServiceIDs) == 0 {
			continue
		}
		out = append(out, Manicurist{
			ID: models.ID(employee.ID), Name: employee.Name, Avatar: models.PublicURL(employee.Avatar),
			ServiceIDs: skills.ServiceIDs, ExtraIDs: orEmpty(skills.ExtraIDs),
		})
	}

	return web.JSON(out)
}

func orEmpty(ids []models.ID) []models.ID {
	if ids == nil {
		return []models.ID{}
	}

	return ids
}
