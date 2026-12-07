package policies

import (
	"slices"

	"go.laravel.com/auth"

	"app/models"
)

var appointments = models.Entity[models.Appointment]()

// ViewAnyAppointment deja ver la agenda de todo el personal. Sin el permiso,
// un empleado ve solo la suya (ViewAgenda).
func ViewAnyAppointment() auth.Ability[models.User] { return can(permission(appointments, "viewAny")) }

// ViewAgenda deja ver la agenda propia a quien es del personal.
func ViewAgenda() auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(user.Employee != nil || user.HasPermission(permission(appointments, "viewAny")))
	})
}

// ViewAppointment deja ver la cita a su titular, a quien atiende alguno de
// sus ítems y a quien ve todas.
func ViewAppointment(appointment *models.Appointment) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		if appointment.UserID != nil && *appointment.UserID == user.ID {
			return nil
		}
		for _, item := range appointment.Items {
			if item.EmployeeID == user.ID {
				return nil
			}
		}

		return auth.Allow(user.HasPermission(permission(appointments, "view")))
	})
}

// BookAppointment deja reservar a cualquier usuario con sesión, para sí.
func BookAppointment() auth.Ability[models.User] {
	return func(*models.User) error { return nil }
}

// CreateAppointment deja agendar como personal: para cualquier cliente,
// saltando horario, cierres y bloqueos. La cita entra confirmada.
func CreateAppointment() auth.Ability[models.User] { return can(permission(appointments, "create")) }

// UpdateItemStatus deja confirmar, rechazar y avanzar un ítem a quien lo
// atiende, o a quien puede editar todas las citas.
func UpdateItemStatus(item *models.AppointmentItem) auth.Ability[models.User] {
	return ownOr(item.EmployeeID, permission(appointments, "update"))
}

// ReassignItem deja cambiar la manicurista o la hora de un ítem.
func ReassignItem(*models.AppointmentItem) auth.Ability[models.User] {
	return can(permission(appointments, "update"))
}

// ChangeAppointment deja al titular cancelar o reprogramar su cita (o
// pedirlo, fuera de plazo).
func ChangeAppointment(appointment *models.Appointment) auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(appointment.UserID != nil && *appointment.UserID == user.ID)
	}
}

// CancelAppointment deja cancelar como personal, a cualquier hora.
func CancelAppointment(*models.Appointment) auth.Ability[models.User] {
	return can(permission(appointments, "update"))
}

// DecideRequest deja aprobar o rechazar una solicitud (y fijar el recargo)
// a la manicurista de alguno de sus ítems o a quien edita todas las citas.
func DecideRequest(appointment *models.Appointment, request *models.AppointmentRequest) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		for _, item := range appointment.Items {
			if item.EmployeeID == user.ID && slices.Contains(request.ItemIDs.V, models.ID(item.ID)) {
				return nil
			}
		}

		return auth.Allow(user.HasPermission(permission(appointments, "update")))
	})
}
