package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// owner crea la cuenta de administrador del dueño, con correo y teléfono
// verificados y el tema oscuro. Si ya existe no la toca.
func owner(ctx context.Context) error {
	exists, err := model.Query[models.User]().WhereEq("nickname", "donbarrigon").Exists(ctx)
	if err != nil || exists {
		return err
	}

	admin, err := models.FindRole(ctx, models.RoleAdmin)
	if err != nil {
		return err
	}
	password, err := hash.Make(ctx, "321654987*/")
	if err != nil {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Nickname = "donbarrigon"
		user.Name = "Andrés Patiño"
		user.Email = "soydonbarrigon@gmail.com"
		user.Phone = "+573242481927"
		user.City = new("Apartadó")
		user.Password = password
		user.Roles = db.NewJSON([]string{admin.Name})
		user.Permissions = admin.Permissions
		user.Preferences = db.NewJSON(map[string]any{"theme": "dark"})
	})

	return err
}

type seedEmployee struct {
	nickname, name, email, phone, city string
	eps, pension                       string
	manager                            bool
	schedule                           []models.DaySchedule
	// services y extras van por nombre, como los crea el seeder del catálogo.
	services, extras []string
	homeService      bool
}

// shift es un día con sus turnos: shift("monday", "09:00", "13:00", "14:00", "18:00").
func shift(day string, hours ...string) models.DaySchedule {
	d := models.DaySchedule{Day: day}
	for i := 0; i+1 < len(hours); i += 2 {
		d.Ranges = append(d.Ranges, models.TimeRange{Start: hours[i], End: hours[i+1]})
	}
	return d
}

// week repite los mismos turnos en varios días.
func week(days []string, hours ...string) []models.DaySchedule {
	var schedule []models.DaySchedule
	for _, day := range days {
		schedule = append(schedule, shift(day, hours...))
	}
	return schedule
}

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday"}

// El gremio de manicuristas: cada una domina las armas de su clase.
var seedEmployees = []seedEmployee{
	{
		nickname: "lyra.forjafilo", name: "Lyra Forjafilo", email: "lyra@example.com", phone: "+573000000011",
		city: "Apartadó", eps: "Sura", pension: "Porvenir",
		schedule: week(weekdays, "09:00", "13:00", "14:00", "18:00"),
		services: []string{"Uñas arrojadizas de Wolverine", "Garras de asesino sigiloso", "Shurikens de francotirador"},
		extras:   []string{"Desgarro", "Golpe crítico", "Retorno", "Filo de escarcha"},
	},
	{
		nickname: "nerea.velonegro", name: "Nerea Velonegro", email: "nerea@example.com", phone: "+573000000012",
		city: "Carepa", eps: "Sanitas", pension: "Protección",
		schedule: week([]string{"tuesday", "wednesday", "thursday", "friday", "saturday"}, "10:00", "19:00"),
		services: []string{"Manicure de daga envenenada", "Uñas de nigromante", "Garras de asesino sigiloso"},
		extras:   []string{"Veneno de basilisco", "Robo de vida", "Runas ígneas"},
	},
	{
		nickname: "brunilda.punohierro", name: "Brunilda Puñohierro", email: "brunilda@example.com", phone: "+573000000013",
		city: "Chigorodó", eps: "Nueva EPS", pension: "Colpensiones",
		schedule: append(
			week([]string{"wednesday", "thursday", "friday", "saturday"}, "08:00", "12:00", "13:00", "17:00"),
			shift("sunday", "09:00", "14:00"),
		),
		services: []string{"Pedicure del berserker", "Uñas arrojadizas de Wolverine"},
		extras:   []string{"Desgarro", "Golpe crítico", "Filo de escarcha", "Robo de vida"},
	},
	{
		nickname: "selene.escarcha", name: "Selene Escarcha", email: "selene@example.com", phone: "+573000000014",
		city: "Turbo", eps: "Compensar", pension: "Porvenir",
		schedule: append(
			week([]string{"monday", "wednesday", "friday"}, "12:00", "20:00"),
			shift("saturday", "09:00", "13:00", "15:00", "19:00"),
		),
		services: []string{
			"Shurikens de francotirador", "Manicure de daga envenenada", "Pedicure del berserker", "Uñas de nigromante",
		},
		extras:      []string{"Filo de escarcha", "Runas ígneas", "Veneno de basilisco"},
		homeService: true,
	},
	{
		// El maestro del gremio: encargado, y también atiende cuando hace falta.
		nickname: "gareth.mantoplata", name: "Gareth Mantoplata", email: "gareth@example.com", phone: "+573000000015",
		city: "Apartadó", eps: "Sura", pension: "Protección", manager: true,
		schedule: append(week(weekdays, "08:00", "17:00"), shift("saturday", "08:00", "12:00")),
		services: []string{
			"Uñas arrojadizas de Wolverine", "Garras de asesino sigiloso", "Manicure de daga envenenada",
			"Shurikens de francotirador", "Pedicure del berserker", "Uñas de nigromante",
		},
		extras: []string{
			"Desgarro", "Robo de vida", "Veneno de basilisco", "Golpe crítico", "Filo de escarcha", "Runas ígneas", "Retorno",
		},
	},
}

// staff crea el personal de prueba con su horario y lo que sabe hacer, con
// la contraseña "password". Va después del catálogo: las habilidades apuntan
// a sus servicios y extras. Si el primero ya existe no toca nada.
func staff(ctx context.Context) error {
	exists, err := model.Query[models.User]().WhereEq("nickname", seedEmployees[0].nickname).Exists(ctx)
	if err != nil || exists {
		return err
	}

	manicurist, err := models.FindRole(ctx, models.RoleManicurist)
	if err != nil {
		return err
	}
	manager, err := models.FindRole(ctx, models.RoleManager)
	if err != nil {
		return err
	}

	services, err := model.Query[models.Service]().Get(ctx)
	if err != nil {
		return err
	}
	serviceIDs := map[string]models.ID{}
	for _, s := range services {
		serviceIDs[s.Draft.V.Name] = models.ID(s.ID)
	}
	extras, err := model.Query[models.Extra]().Get(ctx)
	if err != nil {
		return err
	}
	extraIDs := map[string]models.ID{}
	for _, e := range extras {
		extraIDs[e.Name] = models.ID(e.ID)
	}

	for _, e := range seedEmployees {
		skills := models.Skills{ServiceIDs: []models.ID{}, ExtraIDs: []models.ID{}, HomeService: e.homeService}
		for _, name := range e.services {
			if id, ok := serviceIDs[name]; ok {
				skills.ServiceIDs = append(skills.ServiceIDs, id)
			}
		}
		for _, name := range e.extras {
			if id, ok := extraIDs[name]; ok {
				skills.ExtraIDs = append(skills.ExtraIDs, id)
			}
		}

		roles, permissions := []string{manicurist.Name}, manicurist.Permissions
		if e.manager {
			roles, permissions = append(roles, manager.Name), manager.Permissions
		}
		employee := db.NewJSON(models.Employee{EPS: e.eps, Pension: e.pension, Schedule: e.schedule, Skills: skills})

		_, err := factories.User.Create(ctx, func(user *models.User) {
			user.Nickname = e.nickname
			user.Name = e.name
			user.Email = e.email
			user.Phone = e.phone
			user.City = new(e.city)
			user.Roles = db.NewJSON(roles)
			user.Permissions = permissions
			user.Employee = &employee
		})
		if err != nil {
			return err
		}
	}

	return nil
}
