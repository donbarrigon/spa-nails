package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

// User crea un cliente con correo y teléfono verificados y la contraseña
// "password". Recibe el rol customer al crearse (necesita el seeder roles).
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Nickname:        fmt.Sprintf("user%d", fake.Unique().Number(100000, 999999)),
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		Phone:           fmt.Sprintf("+57300%07d", fake.Unique().Number(0, 9999999)),
		EmailVerifiedAt: new(fake.Now()),
		PhoneVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
	user.PhoneVerifiedAt = nil
}
