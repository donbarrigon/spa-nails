// Package staff es el personal en el dashboard: quién atiende, su horario
// semanal y lo que sabe hacer (servicios, extras y domicilio). Un usuario
// entra al personal con el rol manicurist.
package staff

import (
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/history"
	"app/models"
	"app/policies"
	"app/rules"
)

// Days son los días del horario, en el orden de la semana.
var Days = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

// Member es un empleado como lo ve el dashboard: sin los datos personales
// de la cuenta.
type Member struct {
	ID       int64           `json:"id,string"`
	Name     string          `json:"name"`
	Nickname string          `json:"nickname"`
	Email    string          `json:"email"`
	Phone    string          `json:"phone"`
	Avatar   string          `json:"avatar"`
	Roles    []string        `json:"roles"`
	Employee models.Employee `json:"employee"`
}

func NewMember(user *models.User) Member {
	member := Member{
		ID: user.ID, Name: user.Name, Nickname: user.Nickname, Email: user.Email, Phone: user.Phone,
		Avatar: models.PublicURL(user.Avatar), Roles: user.Roles.V,
	}
	if user.Employee != nil {
		member.Employee = user.Employee.V
	}
	if member.Employee.Schedule == nil {
		member.Employee.Schedule = []models.DaySchedule{}
	}
	member.Employee.Skills.ServiceIDs = orEmpty(member.Employee.Skills.ServiceIDs)
	member.Employee.Skills.ExtraIDs = orEmpty(member.Employee.Skills.ExtraIDs)

	return member
}

// Index es el personal, por nombre.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyStaff()); err != nil {
		return web.Fail(err)
	}
	users, err := model.Query[models.User]().WhereNotNull("employee").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	members := []Member{}
	for i := range users {
		members = append(members, NewMember(&users[i]))
	}

	return web.JSON(members)
}

// NewMemberForm agrega al personal la cuenta con ese correo o teléfono.
type NewMemberForm struct {
	User string `json:"user"`
}

func (f *NewMemberForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.User, rule.Required, rule.Max(255)))
}

// Store agrega una cuenta al personal, sin horario ni habilidades, y le da
// el rol manicurist. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.UpdateStaff()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewMemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := models.FindActiveUser(r, rules.NormalizeLogin(form.User))
	if db.IsNotFound(err) {
		return web.Invalid("user", "No hay ninguna cuenta con ese correo o teléfono.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if user.Employee != nil {
		return web.Invalid("user", "Esta cuenta ya es del personal.")
	}

	manicurist, err := models.FindRole(r, models.RoleManicurist)
	if err != nil {
		return web.Fail(err)
	}
	roles := append(slices.Clone(user.Roles.V), manicurist.Name)
	permissions := slices.Clone(user.Permissions.V)
	for _, name := range manicurist.Permissions.V {
		if !slices.Contains(permissions, name) {
			permissions = append(permissions, name)
		}
	}
	employee := db.NewJSON(models.Employee{Schedule: []models.DaySchedule{}})
	err = model.Update(r, &user, db.Values{
		"employee": &employee, "roles": db.NewJSON(roles), "permissions": db.NewJSON(permissions),
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &user, "Staff add"); err != nil {
		return web.Fail(err)
	}

	return web.Created(NewMember(&user))
}

// EmployeeForm son los datos laborales: horario y habilidades.
type EmployeeForm struct {
	EPS      string     `json:"eps"`
	Pension  string     `json:"pension"`
	Schedule []DayForm  `json:"schedule"`
	Skills   SkillsForm `json:"skills"`
}

func (f *EmployeeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EPS, rule.Max(80)),
		rule.Field(&f.Pension, rule.Max(80)),
		rule.Field(&f.Schedule, rule.Max(len(Days))),
	)
}

type DayForm struct {
	Day    string      `json:"day"`
	Ranges []RangeForm `json:"ranges"`
}

func (d *DayForm) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.Day, rule.Required, rule.In(Days...)),
		rule.Field(&d.Ranges, rule.Max(4)),
	)
}

type RangeForm struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

var clock = rule.Regex(`^([01][0-9]|2[0-3]):[0-5][0-9]$`).Message("Usa la hora en formato 24 h, ej. 08:30.")

func (t *RangeForm) Rules() validation.Rules {
	return validation.For(t,
		rule.Field(&t.Start, rule.Required, clock),
		rule.Field(&t.End, rule.Required, clock),
	)
}

type SkillsForm struct {
	ServiceIDs  []models.ID `json:"service_ids"`
	ExtraIDs    []models.ID `json:"extra_ids"`
	HomeService bool        `json:"home_service"`
}

func (s *SkillsForm) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.ServiceIDs, rule.Max(200), rule.Each(rule.Distinct)),
		rule.Field(&s.ExtraIDs, rule.Max(200), rule.Each(rule.Distinct)),
	)
}

// Update cambia el horario y las habilidades del empleado. Las citas que ya
// tiene no se tocan.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.UpdateStaff()); err != nil {
		return web.Fail(err)
	}
	user, err := booking.Employees().FromRoute(r, "staff")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[EmployeeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := checkSchedule(form.Schedule); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	employee := user.Employee.V
	employee.EPS = form.EPS
	employee.Pension = form.Pension
	employee.Schedule = schedule(form.Schedule)
	employee.Skills = models.Skills{
		ServiceIDs:  form.Skills.ServiceIDs,
		ExtraIDs:    form.Skills.ExtraIDs,
		HomeService: form.Skills.HomeService,
	}
	value := db.NewJSON(employee)
	if err := model.Update(r, &user, db.Values{"employee": &value}); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &user, "Staff update"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(NewMember(&user))
}

// Destroy saca al empleado del personal y le quita el rol manicurist. No
// se puede mientras tenga citas por atender: hay que reasignarlas antes.
// Responde 204.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.UpdateStaff()); err != nil {
		return web.Fail(err)
	}
	user, err := booking.Employees().FromRoute(r, "staff")
	if err != nil {
		return web.Fail(err)
	}

	pending, err := model.Query[models.AppointmentItem]().
		WhereEq("employee_id", user.ID).
		WhereIn("status", []string{string(models.StatusPending), string(models.StatusConfirmed), string(models.StatusInProgress)}).
		WhereGt("ends_at", date.Now(r)).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if pending > 0 {
		return web.Fail(web.Errorf(http.StatusConflict,
			"Tiene %d citas por atender. Reasígnalas antes de sacarla del personal.", pending))
	}

	roles := slices.DeleteFunc(slices.Clone(user.Roles.V), func(role string) bool { return role == models.RoleManicurist })
	if err := model.Update(r, &user, db.Values{"employee": nil, "roles": db.NewJSON(roles)}); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &user, "Staff remove"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// checkSchedule pide un día una sola vez, y en cada día rangos que empiecen
// antes de terminar y no se crucen.
func checkSchedule(days []DayForm) validation.Errors {
	var invalid validation.Errors
	seen := map[string]bool{}
	for i, day := range days {
		if seen[day.Day] {
			invalid.Add(fmt.Sprintf("schedule.%d.day", i), "Este día ya está en el horario.")
		}
		seen[day.Day] = true
		for j, r := range day.Ranges {
			if r.Start >= r.End {
				invalid.Add(fmt.Sprintf("schedule.%d.ranges.%d.end", i, j), "La hora final debe ser después de la inicial.")
				continue
			}
			for k, other := range day.Ranges[:j] {
				if r.Start < other.End && other.Start < r.End {
					invalid.Add(fmt.Sprintf("schedule.%d.ranges.%d.start", i, j),
						fmt.Sprintf("Se cruza con el turno %d de este día.", k+1))
				}
			}
		}
	}

	return invalid
}

// schedule son los días con al menos un turno, en el orden de la semana y
// con los turnos por hora.
func schedule(days []DayForm) []models.DaySchedule {
	out := []models.DaySchedule{}
	for _, name := range Days {
		for _, day := range days {
			if day.Day != name || len(day.Ranges) == 0 {
				continue
			}
			ranges := make([]models.TimeRange, len(day.Ranges))
			for i, r := range day.Ranges {
				ranges[i] = models.TimeRange{Start: r.Start, End: r.End}
			}
			slices.SortFunc(ranges, func(a, b models.TimeRange) int { return compare(a.Start, b.Start) })
			out = append(out, models.DaySchedule{Day: name, Ranges: ranges})
		}
	}

	return out
}

func compare(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}

	return 0
}

func orEmpty(list []models.ID) []models.ID {
	if list == nil {
		return []models.ID{}
	}

	return list
}
