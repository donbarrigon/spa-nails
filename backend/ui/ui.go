// Package ui prepara los datos de las páginas HTML: el usuario listo para
// mostrar, las pestañas del perfil y los helpers de las vistas (íconos,
// nombre del local). Las vistas están en resources/views con la misma
// estructura que la app mobile: shell, components y una carpeta por módulo.
package ui

import (
	"context"
	"html/template"
	"strings"
	"time"
	"unicode"

	"app/models"
)

// AppName es el nombre del local, igual que APP_NAME de la app mobile.
const AppName = "MR Nails"

// empty es el valor vacío en las filas de datos.
const empty = "—"

// colombia es la hora de las fechas con hora (UTC−5, sin horario de verano).
var colombia = time.FixedZone("COT", -5*60*60)

// Section es la sección del menú lateral marcada en la página.
type Section string

const (
	SectionHome    Section = "home"
	SectionProfile Section = "profile"
	// SectionServices es el catálogo público.
	SectionServices Section = "services"
	// SectionAppointments es reservar y "Mis citas".
	SectionAppointments Section = "appointments"
	// SectionAccounts es "Mis cuentas" y el saldo a favor.
	SectionAccounts Section = "accounts"
	// SectionMessages es el chat con el spa.
	SectionMessages Section = "messages"
	// SectionNotifications es la campana.
	SectionNotifications Section = "notifications"
	// SectionNone es login, registro y los enlaces de la cuenta: sin menú.
	SectionNone Section = ""
)

// Page es lo que necesita toda página: su título, la sección del menú y el
// usuario (nil sin sesión).
type Page struct {
	Title   string
	Section Section
	User    *User
}

func NewPage(ctx context.Context, title string, section Section) Page {
	page := Page{Title: title, Section: section}
	if user := models.CurrentUser(ctx); user != nil {
		page.User = NewUser(user)
	}

	return page
}

// Theme es el data-theme del <html>; vacío sigue al sistema.
func (p Page) Theme() string {
	if p.User == nil {
		return ""
	}

	return p.User.Theme
}

// Funcs son los helpers de las vistas (ViewFuncs en bootstrap/app.go).
func Funcs(context.Context) template.FuncMap {
	return template.FuncMap{
		"appName":       func() string { return AppName },
		"brandInitials": func() string { return brandInitials(AppName) },
		"icon":          Icon,
		"verifiedChip": func(verified bool) template.HTML {
			return choose(verified, chip("Verificado", "success"), chip("Sin verificar", "warning"))
		},
		"twoFactorChip": func(label string) template.HTML {
			return choose(label != "", chip(label, "success"), chip("Desactivada", "neutral"))
		},
		"googleChip": func(linked bool) template.HTML {
			return choose(linked, chip("Vinculado", "success"), chip("No vinculado", "neutral"))
		},
		"totpChip": func(confirmed bool) template.HTML {
			return choose(confirmed, chip("Configurada", "success"), chip("Sin configurar", "neutral"))
		},
		"statusChip": chip,
	}
}

// chip es un StatusChip; tone es "success", "warning", "neutral" o "error".
func chip(label, tone string) template.HTML {
	return template.HTML(`<span class="status-chip status-chip--` + tone + `"><span class="status-chip__label">` +
		template.HTMLEscapeString(label) + `</span></span>`)
}

func choose(ok bool, yes, no template.HTML) template.HTML {
	if ok {
		return yes
	}

	return no
}

// Icon es el SVG del ícono name; con label se anuncia a los lectores de
// pantalla, sin él queda oculto.
func Icon(name string, label ...string) template.HTML {
	a11y := `aria-hidden="true"`
	if len(label) > 0 && label[0] != "" {
		a11y = `role="img" aria-label="` + template.HTMLEscapeString(label[0]) + `"`
	}

	return template.HTML(`<svg class="icon" viewBox="0 0 24 24" ` + a11y + `><path d="` + icons[name] + `"/></svg>`)
}

// User son los datos del usuario ya preparados para mostrar.
type User struct {
	Name, FirstName, Initials  string
	AvatarURL, BannerURL       string
	Nickname, Email, Phone     string
	PendingEmail, PendingPhone string
	EmailVerified              bool
	PhoneVerified              bool
	// TwoFactor es la etiqueta del método ("Por correo"...), vacía si está
	// desactivado.
	TwoFactor     string
	TOTPConfirmed bool
	GoogleLinked  bool
	Roles         string
	CreatedAt     string
	// BirthdateISO es AAAA-MM-DD para el <input type="date">; Birthdate es
	// DD/MM/AAAA, o "—".
	BirthdateISO, Birthdate string
	// DocumentType es el código ("CC") para el <select>; Document es "CC 1234", o "—".
	DocumentType, DocumentNumber, Document string
	Address, City                          string
	// Theme es "light", "dark" o vacío (el del dispositivo).
	Theme string
}

func NewUser(u *models.User) *User {
	view := &User{
		Name:          u.Name,
		FirstName:     firstWord(u.Name),
		Initials:      initials(u.Name),
		AvatarURL:     models.PublicURL(u.Avatar),
		BannerURL:     models.PublicURL(u.Banner),
		Nickname:      u.Nickname,
		Email:         u.Email,
		Phone:         u.Phone,
		PendingEmail:  deref(u.PendingEmail),
		PendingPhone:  deref(u.PendingPhone),
		EmailVerified: u.EmailVerifiedAt != nil,
		PhoneVerified: u.PhoneVerifiedAt != nil,
		TOTPConfirmed: u.TOTPConfirmedAt != nil,
		GoogleLinked:  u.GoogleSub != nil,
		Roles:         strings.Join(u.Roles.V, ", "),
		CreatedAt:     u.CreatedAt.In(colombia).Format("02/01/2006"),
		Birthdate:     empty,
		Document:      empty,
		Address:       deref(u.Address),
		City:          deref(u.City),
	}
	if view.Roles == "" {
		view.Roles = "Sin roles"
	}
	if u.TwoFactor != nil {
		view.TwoFactor = TwoFactorLabel(*u.TwoFactor)
	}
	if u.Birthdate != nil {
		view.BirthdateISO = u.Birthdate.String()
		if t, err := time.Parse(time.DateOnly, view.BirthdateISO); err == nil {
			view.Birthdate = t.Format("02/01/2006")
		}
	}
	if u.DocumentType != nil {
		view.DocumentType = string(*u.DocumentType)
	}
	view.DocumentNumber = deref(u.Document)
	if view.DocumentType != "" && view.DocumentNumber != "" {
		view.Document = view.DocumentType + " " + view.DocumentNumber
	}
	if theme, ok := u.Preferences.V["theme"].(string); ok && (theme == "light" || theme == "dark") {
		view.Theme = theme
	}

	return view
}

// ThemeLabel es el tema elegido para mostrar.
func (u *User) ThemeLabel() string {
	switch u.Theme {
	case "light":
		return "Claro"
	case "dark":
		return "Oscuro"
	}

	return "Según el dispositivo"
}

// OrEmpty es value, o "—" si está vacío.
func (u *User) OrEmpty(value string) string {
	if value == "" {
		return empty
	}

	return value
}

func TwoFactorLabel(method models.TwoFactorMethod) string {
	switch method {
	case models.TwoFactorEmail:
		return "Por correo"
	case models.TwoFactorWhatsApp:
		return "Por WhatsApp"
	case models.TwoFactorTOTP:
		return "App de autenticación"
	}

	return ""
}

// Option es una opción de un <select>.
type Option struct {
	Value, Label string
}

// DocumentTypes son los tipos de documento para el <select>.
var DocumentTypes = []Option{
	{string(models.CC), "Cédula de ciudadanía"},
	{string(models.CE), "Cédula de extranjería"},
	{string(models.TI), "Tarjeta de identidad"},
	{string(models.PP), "Pasaporte"},
	{string(models.PPT), "Permiso por protección temporal"},
	{string(models.NIT), "NIT"},
}

// initials son las iniciales de las dos primeras palabras: "Ana María Pérez" → "AM".
func initials(name string) string {
	var out []rune
	for _, word := range strings.Fields(name) {
		if len(out) == 2 {
			break
		}
		out = append(out, unicode.ToUpper([]rune(word)[0]))
	}

	return string(out)
}

// brandInitials es la primera palabra si es una sigla ("MR Nails" → "MR"); si
// no, las iniciales.
func brandInitials(name string) string {
	first := firstWord(name)
	if first != "" && len([]rune(first)) <= 3 && first == strings.ToUpper(first) {
		return first
	}

	return initials(name)
}

func firstWord(s string) string {
	if fields := strings.Fields(s); len(fields) > 0 {
		return fields[0]
	}

	return ""
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
