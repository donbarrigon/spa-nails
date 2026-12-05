package rules

import (
	"context"
	"regexp"

	"go.laravel.com/validation"
)

// Document es el número de documento según su tipo (CC, CE, TI, PP, PPT o NIT).
type Document struct {
	Type string
}

var documentFormats = map[string]*regexp.Regexp{
	"CC":  regexp.MustCompile(`^[0-9]{6,10}$`),
	"TI":  regexp.MustCompile(`^[0-9]{6,10}$`),
	"PPT": regexp.MustCompile(`^[0-9]{6,12}$`),
	// Con o sin dígito de verificación: 900123456-7.
	"NIT": regexp.MustCompile(`^[0-9]{9,10}(-[0-9])?$`),
	"CE":  regexp.MustCompile(`^[A-Z0-9]{5,15}$`),
	"PP":  regexp.MustCompile(`^[A-Z0-9]{5,15}$`),
}

func (d Document) Validate(ctx context.Context, field validation.Field) error {
	format, ok := documentFormats[d.Type]
	if !ok || !format.MatchString(field.String()) {
		return field.Fail("El :attribute no corresponde al tipo de documento.")
	}

	return nil
}
