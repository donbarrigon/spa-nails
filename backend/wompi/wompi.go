// Package wompi es el pago en línea con Wompi (PSE, Nequi, tarjetas,
// Bancolombia): arma el enlace firmado al Web Checkout y verifica los
// eventos que Wompi manda al webhook. El pago se da por hecho solo con el
// evento, nunca con la vuelta del navegador.
//
// Variables: WOMPI_PUBLIC_KEY (pub_test_... o pub_prod_...),
// WOMPI_INTEGRITY_SECRET y WOMPI_EVENTS_SECRET, del panel de Wompi
// (Desarrolladores → Secretos para integración técnica). Sin llave pública
// o sin secreto de integridad, el pago en línea queda apagado.
package wompi

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/config"
)

type Client struct {
	publicKey       string
	integritySecret string
	eventsSecret    string
	checkoutURL     string
}

func New(env *config.Env) *Client {
	return &Client{
		publicKey:       env.String("WOMPI_PUBLIC_KEY", ""),
		integritySecret: env.String("WOMPI_INTEGRITY_SECRET", ""),
		eventsSecret:    env.String("WOMPI_EVENTS_SECRET", ""),
		checkoutURL:     env.String("WOMPI_CHECKOUT_URL", "https://checkout.wompi.co/p/"),
	}
}

// Enabled dice si el pago en línea está configurado.
func (c *Client) Enabled() bool {
	return c != nil && c.publicKey != "" && c.integritySecret != ""
}

// Checkout es lo que se cobra en línea.
type Checkout struct {
	Reference string
	// Pesos se cobran en COP; Wompi recibe centavos.
	Pesos       int64
	RedirectURL string
	Email       string
	FullName    string
}

// CheckoutURL es el enlace al Web Checkout, con la firma de integridad.
func (c *Client) CheckoutURL(checkout Checkout) string {
	cents := strconv.FormatInt(checkout.Pesos*100, 10)
	query := url.Values{}
	query.Set("public-key", c.publicKey)
	query.Set("currency", "COP")
	query.Set("amount-in-cents", cents)
	query.Set("reference", checkout.Reference)
	query.Set("signature:integrity", sha(checkout.Reference+cents+"COP"+c.integritySecret))
	if checkout.RedirectURL != "" {
		query.Set("redirect-url", checkout.RedirectURL)
	}
	if checkout.Email != "" {
		query.Set("customer-data:email", checkout.Email)
	}
	if checkout.FullName != "" {
		query.Set("customer-data:full-name", checkout.FullName)
	}

	return c.checkoutURL + "?" + query.Encode()
}

// Status es el estado de una transacción. PENDING no es final.
type Status string

const (
	Approved Status = "APPROVED"
	Declined Status = "DECLINED"
	Voided   Status = "VOIDED"
	Error    Status = "ERROR"
	Pending  Status = "PENDING"
)

// Transaction es lo que trae el evento transaction.updated.
type Transaction struct {
	ID            string `json:"id"`
	AmountInCents int64  `json:"amount_in_cents"`
	Reference     string `json:"reference"`
	Currency      string `json:"currency"`
	Status        Status `json:"status"`
}

// Event es un evento del webhook.
type Event struct {
	Event       string                     `json:"event"`
	Data        map[string]json.RawMessage `json:"data"`
	Environment string                     `json:"environment"`
	Signature   struct {
		Properties []string `json:"properties"`
		Checksum   string   `json:"checksum"`
	} `json:"signature"`
	Timestamp int64 `json:"timestamp"`
}

// ErrSignature es un evento que no firmó Wompi.
var ErrSignature = errors.New("wompi: invalid event signature")

// Verify revisa la firma del evento: SHA-256 de los valores de
// signature.properties (rutas dentro de data), el timestamp y el secreto de
// eventos. Responde la transacción si es transaction.updated.
func (c *Client) Verify(body []byte) (*Transaction, error) {
	if c == nil || c.eventsSecret == "" {
		return nil, ErrSignature
	}
	var event Event
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, ErrSignature
	}
	var data any
	raw, _ := json.Marshal(event.Data)
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if err := decoder.Decode(&data); err != nil {
		return nil, ErrSignature
	}

	var signed strings.Builder
	for _, property := range event.Signature.Properties {
		value, ok := lookup(data, property)
		if !ok {
			return nil, ErrSignature
		}
		signed.WriteString(value)
	}
	signed.WriteString(strconv.FormatInt(event.Timestamp, 10))
	signed.WriteString(c.eventsSecret)
	if subtle.ConstantTimeCompare([]byte(sha(signed.String())), []byte(strings.ToLower(event.Signature.Checksum))) != 1 {
		return nil, ErrSignature
	}
	if event.Event != "transaction.updated" {
		return nil, nil
	}
	var transaction Transaction
	if err := json.Unmarshal(event.Data["transaction"], &transaction); err != nil {
		return nil, fmt.Errorf("wompi: transaction: %w", err)
	}

	return &transaction, nil
}

// lookup es el valor en texto de path ("transaction.id") dentro de data.
func lookup(data any, path string) (string, bool) {
	for _, key := range strings.Split(path, ".") {
		object, ok := data.(map[string]any)
		if !ok {
			return "", false
		}
		if data, ok = object[key]; !ok {
			return "", false
		}
	}
	switch value := data.(type) {
	case string:
		return value, true
	case json.Number:
		return value.String(), true
	case bool:
		return strconv.FormatBool(value), true
	case nil:
		return "", true
	}

	return "", false
}

func sha(text string) string {
	sum := sha256.Sum256([]byte(text))

	return hex.EncodeToString(sum[:])
}

// Sign firma un evento como lo haría Wompi; para los tests.
func (c *Client) Sign(values []string, timestamp int64) string {
	return sha(strings.Join(values, "") + strconv.FormatInt(timestamp, 10) + c.eventsSecret)
}
