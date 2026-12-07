package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestTheStaffSeedFillsTheGuildWithSchedulesAndSkills(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.TravelTo(sunday)
	client.Seed("catalog", "staff", "staff")

	staff, err := model.Query[models.User]().WhereNotNull("employee").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(staff) != 5 {
		t.Fatalf("the seed should create 5 employees once, got %d", len(staff))
	}
	for _, user := range staff {
		employee := user.Employee.V
		if len(employee.Schedule) == 0 || len(employee.Skills.ServiceIDs) == 0 || len(employee.Skills.ExtraIDs) == 0 {
			t.Fatalf("%s needs a schedule and skills: %+v", user.Name, employee)
		}
	}
	client.AssertDatabaseHas("users", map[string]any{"nickname": "gareth.mantoplata"})

	gareth := staff[len(staff)-1]
	if !gareth.HasRole(models.RoleManager) || !gareth.HasRole(models.RoleManicurist) {
		t.Fatalf("Gareth is the guild master and also works: %v", gareth.Roles.V)
	}

	client.GetJSON("/api/booking/manicurists").AssertOK().AssertJSONCount("", 5)

	// Lyra trabaja el lunes de 9 a 13 y de 14 a 18: hay horarios para su servicio.
	client.ActingAs(&staff[0]).PostJSON("/api/booking/availability", map[string]any{
		"date": monday,
		"items": []map[string]any{{
			"person_name": "Ana",
			"service_id":  staff[0].Employee.V.Skills.ServiceIDs[0],
			"employee_id": staff[0].ID,
		}},
	}).AssertOK().AssertJSONPath("closed", false).AssertJSONMatches(func(j *webtest.JSON) {
		j.CountBetween("slots", 1, 100)
		j.Etc()
	})
}
