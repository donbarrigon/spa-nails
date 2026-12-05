// Package accounts crea los enlaces y códigos de la cuenta y los envía por
// correo o WhatsApp: verificar correo y teléfono, recuperar la contraseña,
// el segundo paso del login, el login por WhatsApp y el cambio de correo o
// teléfono.
package accounts

import (
	"context"
	"time"

	"go.laravel.com/mail"

	"app/mails"
	"app/models"
	"app/rules"
	"app/services"
)

const (
	verifyEmailTTL   = 24 * time.Hour
	resetPasswordTTL = 60 * time.Minute
	verifyPhoneTTL   = 15 * time.Minute
	resetCodeTTL     = 15 * time.Minute
	// SecondFactorTTL es lo que dura el código del segundo paso, y también el
	// login a medio camino que lo espera.
	SecondFactorTTL = 10 * time.Minute
	// LoginCodeTTL es lo que dura el código del login por WhatsApp.
	LoginCodeTTL   = 10 * time.Minute
	changeEmailTTL = 24 * time.Hour
	changePhoneTTL = 15 * time.Minute
	// RevertChangeTTL es el tiempo para deshacer un cambio de correo o teléfono.
	RevertChangeTTL = 7 * 24 * time.Hour
)

// SendVerifyEmail envía el enlace para confirmar el correo. El token guarda el
// correo: si el usuario lo cambia, el enlace ya no sirve.
func SendVerifyEmail(ctx context.Context, user *models.User) error {
	token, err := models.IssueLink(ctx, user.ID, models.TokenVerifyEmail, models.TokenData{Email: user.Email}, verifyEmailTTL)
	if err != nil {
		return err
	}

	return mail.To(user).Send(ctx, mails.VerifyEmail{User: *user, Token: token, Hours: int(verifyEmailTTL.Hours())})
}

// SendResetPasswordLink envía por correo el enlace para cambiar la contraseña.
func SendResetPasswordLink(ctx context.Context, user *models.User) error {
	token, err := models.IssueLink(ctx, user.ID, models.TokenResetPassword, models.TokenData{Email: user.Email}, resetPasswordTTL)
	if err != nil {
		return err
	}

	return mail.To(user).Send(ctx, mails.ResetPassword{User: *user, Token: token, Minutes: int(resetPasswordTTL.Minutes())})
}

// SendVerifyPhone envía por WhatsApp el código para confirmar el teléfono.
func SendVerifyPhone(ctx context.Context, user *models.User) error {
	return sendCode(ctx, user, models.TokenVerifyPhone, models.TokenData{Phone: user.Phone}, verifyPhoneTTL)
}

// SendResetPasswordCode envía por WhatsApp el código para cambiar la contraseña.
func SendResetPasswordCode(ctx context.Context, user *models.User) error {
	return sendCode(ctx, user, models.TokenResetPasswordCode, models.TokenData{Phone: user.Phone}, resetCodeTTL)
}

// SendLoginCode envía por WhatsApp el código para entrar sin contraseña.
func SendLoginCode(ctx context.Context, user *models.User, remember bool) error {
	return sendCode(ctx, user, models.TokenLoginCode, models.TokenData{Phone: user.Phone, Remember: remember}, LoginCodeTTL)
}

// SendSecondFactor envía el código del segundo paso por method. Con la app de
// autenticación no envía nada: el código lo da la app. Es el mismo token por
// correo y por WhatsApp: pedirlo por un canal invalida el del otro.
func SendSecondFactor(ctx context.Context, user *models.User, method models.TwoFactorMethod) error {
	switch method {
	case models.TwoFactorEmail:
		code, err := models.IssueCode(ctx, user.ID, models.TokenSecondFactor, models.TokenData{}, SecondFactorTTL)
		if err != nil {
			return err
		}
		return mail.To(user).Send(ctx, mails.SecondFactor{User: *user, Code: code, Minutes: int(SecondFactorTTL.Minutes())})
	case models.TwoFactorWhatsApp:
		return sendCode(ctx, user, models.TokenSecondFactor, models.TokenData{}, SecondFactorTTL)
	}

	return nil
}

// SendPasswordChanged avisa del cambio de contraseña, solo a un correo verificado.
func SendPasswordChanged(ctx context.Context, user *models.User) error {
	if user.EmailVerifiedAt == nil {
		return nil
	}

	return mail.To(user).Send(ctx, mails.PasswordChanged{User: *user})
}

// SendTwoFactorDisabled avisa que se desactivó el segundo paso, solo a un
// correo verificado.
func SendTwoFactorDisabled(ctx context.Context, user *models.User) error {
	if user.EmailVerifiedAt == nil {
		return nil
	}

	return mail.To(user).Send(ctx, mails.TwoFactorDisabled{User: *user})
}

// SendChangeEmail envía al correo nuevo (PendingEmail) el enlace para
// confirmarlo. El token guarda ese correo: si después pide otro o cancela, el
// enlace ya no sirve.
func SendChangeEmail(ctx context.Context, user *models.User) error {
	email := *user.PendingEmail
	token, err := models.IssueLink(ctx, user.ID, models.TokenChangeEmail, models.TokenData{Email: email}, changeEmailTTL)
	if err != nil {
		return err
	}

	to := mail.Address{Name: user.Name, Email: email}

	return mail.To(to).Send(ctx, mails.ChangeEmail{User: *user, Token: token, Hours: int(changeEmailTTL.Hours())})
}

// SendEmailChanged avisa al correo anterior del cambio, con un enlace para
// deshacerlo. Solo si ese correo era del usuario (estaba verificado).
func SendEmailChanged(ctx context.Context, user *models.User, oldEmail string) error {
	token, err := models.IssueExtraLink(ctx, user.ID, models.TokenRevertEmail, models.TokenData{Email: oldEmail}, RevertChangeTTL)
	if err != nil {
		return err
	}

	to := mail.Address{Name: user.Name, Email: oldEmail}

	return mail.To(to).Send(ctx, mails.EmailChanged{User: *user, Token: token, Days: int(RevertChangeTTL.Hours() / 24)})
}

// SendChangePhone envía por WhatsApp al teléfono nuevo (PendingPhone) el
// código para confirmarlo.
func SendChangePhone(ctx context.Context, user *models.User) error {
	phone := *user.PendingPhone
	code, err := models.IssueCode(ctx, user.ID, models.TokenChangePhone, models.TokenData{Phone: phone}, changePhoneTTL)
	if err != nil {
		return err
	}

	return services.From(ctx).WhatsApp.SendCode(ctx, phone, code)
}

// SendPhoneChanged avisa por WhatsApp al teléfono anterior del cambio, con un
// enlace para deshacerlo.
func SendPhoneChanged(ctx context.Context, user *models.User, oldPhone string) error {
	token, err := models.IssueExtraLink(ctx, user.ID, models.TokenRevertPhone, models.TokenData{Phone: oldPhone}, RevertChangeTTL)
	if err != nil {
		return err
	}

	return services.From(ctx).WhatsApp.SendPhoneChanged(ctx, oldPhone, rules.MaskPhone(user.Phone), token)
}

func sendCode(ctx context.Context, user *models.User, kind models.TokenType, data models.TokenData, ttl time.Duration) error {
	code, err := models.IssueCode(ctx, user.ID, kind, data, ttl)
	if err != nil {
		return err
	}

	return services.From(ctx).WhatsApp.SendCode(ctx, user.Phone, code)
}
