package models

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
)

// User es un cliente o un empleado (Employee no es nil). El correo y el
// teléfono de la cuenta siempre están verificados o esperando su primera
// verificación; un correo o teléfono nuevo queda en Pending* hasta confirmarlo.
type User struct {
	// ID va como texto en el JSON: así lo leen los clientes en Dart.
	ID       int64  `json:"id,string"`
	Nickname string `json:"nickname"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	// Phone va en formato internacional con + y solo dígitos, ej. +573001234567.
	Phone        string  `json:"phone"`
	PendingEmail *string `json:"pending_email"`
	PendingPhone *string `json:"pending_phone"`
	Password     string  `json:"-"`

	// Roles y Permissions son nombres de las tablas roles y permissions. Al
	// crear el usuario reciben el rol customer y una copia de sus permisos.
	Roles       db.JSON[[]string] `json:"roles" db:",default"`
	Permissions db.JSON[[]string] `json:"permissions" db:",default"`

	// Avatar y Banner son rutas en el disco público; vacías si no tiene imagen.
	// En el JSON van como URL (ver MarshalJSON).
	Avatar        string                  `json:"avatar" db:",default"`
	Banner        string                  `json:"banner" db:",default"`
	Birthdate     *date.Date              `json:"birthdate"`
	DocumentType  *DocumentType           `json:"document_type"`
	Document      *string                 `json:"document"`
	Address       *string                 `json:"address"`
	City          *string                 `json:"city"`
	Preferences   db.JSON[map[string]any] `json:"preferences" db:",default"`
	Employee      *db.JSON[Employee]      `json:"employee"`
	Notifications db.JSON[Notifications]  `json:"notifications" db:",default"`

	RememberToken   *string    `json:"-"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	PhoneVerifiedAt *time.Time `json:"phone_verified_at"`
	// TwoFactor es el método preferido del segundo paso; nil = desactivado.
	TwoFactor       *TwoFactorMethod `json:"two_factor"`
	TOTPSecret      *string          `json:"-" db:"totp_secret"`
	TOTPConfirmedAt *time.Time       `json:"totp_confirmed_at" db:"totp_confirmed_at"`
	TOTPLastStep    *int64           `json:"-" db:"totp_last_step"`
	GoogleSub       *string          `json:"-"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

// DocumentType se guarda como "CC", "CE", "TI", "PP", "PPT" o "NIT".
type DocumentType string

const (
	CC  DocumentType = "CC"  // Cédula de ciudadanía
	CE  DocumentType = "CE"  // Cédula de extranjería
	TI  DocumentType = "TI"  // Tarjeta de identidad
	PP  DocumentType = "PP"  // Pasaporte
	PPT DocumentType = "PPT" // Permiso por protección temporal
	NIT DocumentType = "NIT" // Número de identificación tributaria
)

// TwoFactorMethod dice de dónde sale el código del segundo paso.
type TwoFactorMethod string

const (
	TwoFactorEmail    TwoFactorMethod = "email"
	TwoFactorWhatsApp TwoFactorMethod = "whatsapp"
	// TwoFactorTOTP es una app de autenticación (Google Authenticator, Authy...).
	TwoFactorTOTP TwoFactorMethod = "totp"
)

// Channel es por dónde recibe avisos el usuario.
type Channel string

const (
	ChannelPush     Channel = "push"
	ChannelEmail    Channel = "email"
	ChannelWhatsApp Channel = "whatsapp"
)

// Notifications guarda por dónde recibe avisos el usuario. Los de citas y las
// promociones van aparte: puede querer recordatorios y no promociones.
type Notifications struct {
	// Appointments son los canales de los avisos de sus citas, además de la
	// campana y el push, que siempre van: email y/o whatsapp.
	Appointments []Channel `json:"appointments"`
	// Promotions es el consentimiento por canal; sin entrada = no acepta.
	Promotions       []PromotionConsent `json:"promotions"`
	PromotionsSeenAt *time.Time         `json:"promotions_seen_at"`
}

type PromotionConsent struct {
	Channel   Channel   `json:"channel"`
	GrantedAt time.Time `json:"granted_at"`
}

// Employee son los datos laborales, solo de empleados.
type Employee struct {
	EPS     string `json:"eps"`
	Pension string `json:"pension"`
	// Schedule es el horario semanal. Un día que no aparece no trabaja.
	Schedule []DaySchedule `json:"schedule"`
	Skills   Skills        `json:"skills"`
}

// DaySchedule son los rangos de trabajo de un día; varios = turno partido.
// Day es el día en inglés y minúsculas, como time.Weekday: "monday".
type DaySchedule struct {
	Day    string      `json:"day"`
	Ranges []TimeRange `json:"ranges"`
}

// TimeRange va en "HH:MM" (24 h), que se puede comparar como texto.
type TimeRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// Skills es lo que sabe hacer el empleado: solo se le asignan citas con
// estos servicios y extras.
type Skills struct {
	ServiceIDs  []ID `json:"service_ids"`
	ExtraIDs    []ID `json:"extra_ids"`
	HomeService bool `json:"home_service"`
}

// Creating le da al usuario nuevo el rol customer, con los permisos que ese
// rol tiene en la tabla roles, si no trae roles propios.
func (u *User) Creating(ctx context.Context) error {
	if len(u.Roles.V) == 0 {
		customer, err := FindRole(ctx, RoleCustomer)
		if err != nil {
			return err
		}
		u.Roles = db.NewJSON([]string{customer.Name})
		u.Permissions = db.NewJSON(slices.Clone(customer.Permissions.V))
	}
	if u.Permissions.V == nil {
		u.Permissions = db.NewJSON([]string{})
	}
	if u.Preferences.V == nil {
		u.Preferences = db.NewJSON(map[string]any{})
	}
	if u.Notifications.V.Appointments == nil {
		u.Notifications.V.Appointments = []Channel{}
	}
	if u.Notifications.V.Promotions == nil {
		u.Notifications.V.Promotions = []PromotionConsent{}
	}

	return nil
}

// MarshalJSON agrega lo que los clientes leen y no es una columna: las URLs de
// las imágenes y si tiene Google vinculado (el sub nunca sale del servidor).
func (u User) MarshalJSON() ([]byte, error) {
	type user User

	return json.Marshal(struct {
		user
		Avatar       string `json:"avatar"`
		Banner       string `json:"banner"`
		GoogleLinked bool   `json:"google_linked"`
	}{user(u), PublicURL(u.Avatar), PublicURL(u.Banner), u.GoogleSub != nil})
}

// PublicURL es la URL de un archivo del disco público; "" si path está vacío.
func PublicURL(path string) string {
	if path == "" {
		return ""
	}

	return "/storage/" + path
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// WhatsAppNumber es el teléfono si está verificado; vacío = sin WhatsApp.
func (u User) WhatsAppNumber() string {
	if u.PhoneVerifiedAt == nil {
		return ""
	}

	return u.Phone
}

// WantsAppointmentsBy dice si eligió channel para los avisos de sus citas.
func (u *User) WantsAppointmentsBy(channel Channel) bool {
	return slices.Contains(u.Notifications.V.Appointments, channel)
}

// AcceptsPromotionsBy dice si aceptó recibir promociones por channel.
func (u *User) AcceptsPromotionsBy(channel Channel) bool {
	return slices.ContainsFunc(u.Notifications.V.Promotions, func(c PromotionConsent) bool { return c.Channel == channel })
}

// HasRole dice si el usuario tiene el rol name.
func (u *User) HasRole(name string) bool {
	return slices.Contains(u.Roles.V, name)
}

// IsAdmin dice si el usuario tiene el rol admin, que puede todo.
func (u *User) IsAdmin() bool {
	return u.HasRole(RoleAdmin)
}

// HasPermission dice si el usuario tiene el permiso name, o todos ("*").
func (u *User) HasPermission(name string) bool {
	return slices.Contains(u.Permissions.V, name) || slices.Contains(u.Permissions.V, AllPermissions)
}

// CanUseTwoFactor dice si method sirve como segundo paso: el correo o el
// teléfono verificados, o la app de autenticación confirmada.
func (u *User) CanUseTwoFactor(method TwoFactorMethod) bool {
	switch method {
	case TwoFactorEmail:
		return u.EmailVerifiedAt != nil
	case TwoFactorWhatsApp:
		return u.PhoneVerifiedAt != nil
	case TwoFactorTOTP:
		return u.TOTPConfirmedAt != nil
	}

	return false
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
