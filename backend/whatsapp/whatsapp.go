// Package whatsapp envía mensajes por la WhatsApp Cloud API de Meta.
//
// Solo se envían plantillas aprobadas: es lo único que Meta deja mandar a
// quien no le ha escrito antes al número del negocio. Los códigos van con una
// plantilla de categoría AUTHENTICATION con botón "copiar código".
package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

type Client struct {
	api *httpclient.Client
	// messagesPath es /{versión}/{phone_number_id}/messages.
	messagesPath string
	otpTemplate  string
	// phoneChangedTemplate avisa al teléfono anterior de un cambio, con un
	// botón de enlace para deshacerlo.
	phoneChangedTemplate string
	language             string
	configured           bool
	// logOnly escribe los mensajes en el log en vez de enviarlos, cuando falta
	// la configuración fuera de producción.
	logOnly bool
}

// New arma el cliente con las variables WHATSAPP_*. Sin token o sin número no
// falla aquí, para que los comandos de consola arranquen sin .env: falla al
// enviar en producción, y fuera de producción escribe el código en el log.
func New(env *config.Env) *Client {
	phoneID := env.String("WHATSAPP_PHONE_NUMBER_ID", "")
	token := env.String("WHATSAPP_ACCESS_TOKEN", "")
	template := env.String("WHATSAPP_OTP_TEMPLATE", "")

	return &Client{
		api: httpclient.BaseURL(env.String("WHATSAPP_API_URL", "https://graph.facebook.com")).
			Token(token).
			AcceptJSON().
			EnsureSuccessful(),
		messagesPath:         fmt.Sprintf("/%s/%s/messages", env.String("WHATSAPP_API_VERSION", "v23.0"), phoneID),
		otpTemplate:          template,
		phoneChangedTemplate: env.String("WHATSAPP_PHONE_CHANGED_TEMPLATE", ""),
		language:             env.String("WHATSAPP_TEMPLATE_LANGUAGE", "es_MX"),
		configured:           phoneID != "" && token != "" && template != "",
		logOnly:              env.String("APP_ENV", "production") != "production",
	}
}

// SendCode envía un código de un solo uso a phone, en formato internacional
// con + (ej. +573001234567).
func (c *Client) SendCode(ctx context.Context, phone, code string) error {
	if !c.configured {
		if c.logOnly {
			slog.InfoContext(ctx, "whatsapp: not configured, code not sent", "phone", phone, "code", code)
			return nil
		}
		return errors.New("whatsapp: set WHATSAPP_PHONE_NUMBER_ID, WHATSAPP_ACCESS_TOKEN and WHATSAPP_OTP_TEMPLATE")
	}

	// Las plantillas de autenticación llevan el código dos veces: en el cuerpo
	// y en el botón "copiar código".
	if err := c.sendTemplate(ctx, phone, c.otpTemplate, code, code); err != nil {
		return fmt.Errorf("whatsapp: send code: %w", err)
	}

	return nil
}

// SendPhoneChanged avisa a phone (el teléfono anterior) que la cuenta cambió
// al teléfono masked. El botón de la plantilla es un enlace a
// {APP_URL}/revert-phone?token={{1}}: token va como su parámetro.
func (c *Client) SendPhoneChanged(ctx context.Context, phone, masked, token string) error {
	if !c.configured || c.phoneChangedTemplate == "" {
		if c.logOnly {
			slog.InfoContext(ctx, "whatsapp: not configured, phone changed notice not sent", "phone", phone, "token", token)
			return nil
		}
		return errors.New("whatsapp: set WHATSAPP_PHONE_CHANGED_TEMPLATE")
	}
	if err := c.sendTemplate(ctx, phone, c.phoneChangedTemplate, masked, token); err != nil {
		return fmt.Errorf("whatsapp: send phone changed: %w", err)
	}

	return nil
}

// sendTemplate envía una plantilla con un parámetro en el cuerpo y otro en el
// botón de enlace.
func (c *Client) sendTemplate(ctx context.Context, phone, template, text, button string) error {
	body := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                Number(phone),
		"type":              "template",
		"template": map[string]any{
			"name":     template,
			"language": map[string]string{"code": c.language},
			"components": []any{
				map[string]any{"type": "body", "parameters": []any{map[string]string{"type": "text", "text": text}}},
				map[string]any{
					"type":       "button",
					"sub_type":   "url",
					"index":      "0",
					"parameters": []any{map[string]string{"type": "text", "text": button}},
				},
			},
		},
	}
	_, err := c.api.JSON(body).Post(ctx, c.messagesPath)

	return err
}

// Number deja solo los dígitos: +57 300-123 4567 → 573001234567.
func Number(phone string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
}
