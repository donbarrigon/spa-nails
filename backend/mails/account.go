// Package mails tiene los correos de la aplicación.
package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

// VerifyEmail lleva el enlace para confirmar el correo.
type VerifyEmail struct {
	User  models.User
	Token string
	Hours int
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{Subject: "Confirma tu correo", View: "mails.verify-email", Data: m}
}

// ResetPassword lleva el enlace para cambiar la contraseña olvidada.
type ResetPassword struct {
	User    models.User
	Token   string
	Minutes int
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{Subject: "Restablece tu contraseña", View: "mails.reset-password", Data: m}
}

// SecondFactor lleva el código del segundo paso del inicio de sesión.
type SecondFactor struct {
	User    models.User
	Code    string
	Minutes int
}

func (m SecondFactor) Build() mail.Message {
	return mail.Message{Subject: "Tu código para iniciar sesión", View: "mails.second-factor", Data: m}
}

// PasswordChanged avisa que se cambió la contraseña.
type PasswordChanged struct {
	User models.User
}

func (m PasswordChanged) Build() mail.Message {
	return mail.Message{Subject: "Se cambió tu contraseña", View: "mails.password-changed", Data: m}
}

// TwoFactorDisabled avisa que se desactivó el segundo paso.
type TwoFactorDisabled struct {
	User models.User
}

func (m TwoFactorDisabled) Build() mail.Message {
	return mail.Message{Subject: "Se desactivó la verificación en dos pasos", View: "mails.two-factor-disabled", Data: m}
}

// ChangeEmail lleva al correo nuevo el enlace para confirmar el cambio.
type ChangeEmail struct {
	User  models.User
	Token string
	Hours int
}

func (m ChangeEmail) Build() mail.Message {
	return mail.Message{Subject: "Confirma tu correo nuevo", View: "mails.change-email", Data: m}
}

// EmailChanged avisa al correo anterior que se cambió, con un enlace para
// deshacerlo.
type EmailChanged struct {
	User  models.User
	Token string
	Days  int
}

func (m EmailChanged) Build() mail.Message {
	return mail.Message{Subject: "Se cambió el correo de tu cuenta", View: "mails.email-changed", Data: m}
}

// Notice es un aviso de la app por correo: el de una cita o una promoción.
// Link es la pantalla que abre (ruta, ej. /appointments/12); Unsubscribe, el
// enlace firmado para dejar de recibir promociones por correo.
type Notice struct {
	Name        string
	Title       string
	Body        string
	Link        string
	Unsubscribe string
}

func (m Notice) Build() mail.Message {
	return mail.Message{Subject: m.Title, View: "mails.notice", Data: m}
}
