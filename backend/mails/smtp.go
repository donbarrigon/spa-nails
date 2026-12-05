package mails

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/mail"
)

// SMTP envía por un servidor SMTP (el de un proveedor, o Mailpit en
// desarrollo). Laravel for Go no trae este transporte.
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
	// Scheme es "smtps" para TLS desde la conexión (puerto 465), o "smtp" para
	// conexión en claro que pasa a TLS con STARTTLS si el servidor lo ofrece.
	Scheme  string
	Timeout time.Duration
}

// NewSMTP lee MAIL_HOST, MAIL_PORT, MAIL_USERNAME, MAIL_PASSWORD y
// MAIL_SCHEME, con los mismos nombres que Laravel en PHP.
func NewSMTP(env *config.Env) SMTP {
	port := env.Int("MAIL_PORT", 1025)
	scheme := env.String("MAIL_SCHEME", "")
	if scheme == "" && port == 465 {
		scheme = "smtps"
	}

	return SMTP{
		Host:     env.String("MAIL_HOST", "127.0.0.1"),
		Port:     port,
		Username: env.String("MAIL_USERNAME", ""),
		Password: env.String("MAIL_PASSWORD", ""),
		Scheme:   scheme,
		Timeout:  10 * time.Second,
	}
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	client, err := s.dial(ctx)
	if err != nil {
		return fmt.Errorf("smtp: connect to %s: %w", s.Host, err)
	}
	defer client.Close()

	if s.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return fmt.Errorf("smtp: auth: %w", err)
		}
	}
	if err := client.Mail(email.From.Email); err != nil {
		return fmt.Errorf("smtp: from: %w", err)
	}
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, to := range list {
			if err := client.Rcpt(to.Email); err != nil {
				return fmt.Errorf("smtp: to %s: %w", to.Email, err)
			}
		}
	}

	body, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp: data: %w", err)
	}
	if _, err := body.Write(message); err != nil {
		return fmt.Errorf("smtp: data: %w", err)
	}
	if err := body.Close(); err != nil {
		return fmt.Errorf("smtp: data: %w", err)
	}

	return client.Quit()
}

func (s SMTP) dial(ctx context.Context) (*smtp.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()

	address := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	tlsConfig := &tls.Config{ServerName: s.Host}

	var conn net.Conn
	var err error
	if s.Scheme == "smtps" {
		conn, err = (&tls.Dialer{Config: tlsConfig}).DialContext(ctx, "tcp", address)
	} else {
		conn, err = (&net.Dialer{}).DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return nil, err
	}
	// Todo el envío, no solo la conexión, debe terminar a tiempo.
	if err := conn.SetDeadline(time.Now().Add(s.Timeout)); err != nil {
		conn.Close()
		return nil, err
	}

	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if s.Scheme != "smtps" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsConfig); err != nil {
				client.Close()
				return nil, err
			}
		}
	}

	return client, nil
}
