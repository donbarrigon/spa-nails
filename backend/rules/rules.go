// Package rules tiene las reglas de validación propias de la aplicación.
package rules

import (
	"context"
	"regexp"
	"strings"
	"unicode"

	"go.laravel.com/validation"
)

var phoneFormat = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// NormalizePhone quita espacios y separadores (-, ., paréntesis) y cambia el
// prefijo internacional 00 por +: "0057 300-123 4567" → "+573001234567".
// Las reglas Phone y EmailOrPhone validan el número ya normalizado, así que
// el handler debe normalizarlo igual antes de usarlo.
func NormalizePhone(phone string) string {
	phone = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || strings.ContainsRune("-.()", r) {
			return -1
		}
		return r
	}, phone)
	if rest, ok := strings.CutPrefix(phone, "00"); ok {
		return "+" + rest
	}

	return phone
}

// NormalizeLogin deja el correo en minúsculas, o normaliza el teléfono si no
// tiene @.
func NormalizeLogin(login string) string {
	login = strings.ToLower(strings.TrimSpace(login))
	if strings.Contains(login, "@") {
		return login
	}

	return NormalizePhone(login)
}

// IsPhone dice si phone (ya normalizado) va con + y un código de país conocido.
func IsPhone(phone string) bool {
	if !phoneFormat.MatchString(phone) {
		return false
	}
	for _, code := range PhoneCodes {
		if strings.HasPrefix(phone, code) {
			return true
		}
	}

	return false
}

// Phone acepta un teléfono con código de país conocido, ej. +57 300 123 4567.
type Phone struct{}

func (Phone) Validate(ctx context.Context, field validation.Field) error {
	if !IsPhone(NormalizePhone(field.String())) {
		return field.Fail("El campo :attribute debe incluir el código de país (ej. +57) y solo números.")
	}

	return nil
}

// EmailOrPhone acepta un correo, o un teléfono con código de país conocido.
type EmailOrPhone struct{}

func (EmailOrPhone) Validate(ctx context.Context, field validation.Field) error {
	login := NormalizeLogin(field.String())
	if strings.Contains(login, "@") {
		if !emailFormat.MatchString(login) {
			return field.Fail("Escribe un correo válido o un teléfono con el código de país (ej. +57).")
		}
		return nil
	}
	if !IsPhone(login) {
		return field.Fail("Escribe un correo válido o un teléfono con el código de país (ej. +57).")
	}

	return nil
}

var emailFormat = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// Username acepta un apodo de 3 a 30 caracteres que empieza con letra, con
// solo letras, números, ".", "_" y "-", sin dos signos seguidos y sin
// terminar en signo. Igual que Rules.isUsername en packages/shared.
type Username struct{}

func (Username) Validate(ctx context.Context, field validation.Field) error {
	if !isUsername(field.String(), 3, 30) {
		return field.Fail("El campo :attribute debe empezar con una letra y tener de 3 a 30 letras, números, puntos, guiones o guiones bajos, sin dos signos seguidos ni al final.")
	}

	return nil
}

func isUsername(value string, min, max int) bool {
	chars := []rune(value)
	if len(chars) < min || len(chars) > max || !unicode.IsLetter(chars[0]) {
		return false
	}

	alphaNum := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }
	for i, c := range chars {
		if alphaNum(c) {
			continue
		}
		if !strings.ContainsRune("._-", c) || !alphaNum(chars[i-1]) {
			return false
		}
	}

	return alphaNum(chars[len(chars)-1])
}

// MaskPhone deja visibles el código de país y los últimos 4 dígitos:
// +573001234567 → +57******4567.
func MaskPhone(phone string) string {
	code := "+"
	for _, c := range PhoneCodes {
		if strings.HasPrefix(phone, c) {
			code = c
			break
		}
	}
	number := phone[len(code):]
	visible := max(len(number)-4, 0)

	return code + strings.Repeat("*", visible) + number[visible:]
}
