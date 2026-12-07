package push

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

// fcm envía por la API HTTP v1 de Firebase Cloud Messaging, con un token
// OAuth de la cuenta de servicio que se renueva antes de vencer.
type fcm struct {
	account *serviceAccount
	// loadErr es por qué no se pudo leer la cuenta de servicio.
	loadErr error

	mu      sync.Mutex
	token   string
	expires time.Time
}

type serviceAccount struct {
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`

	key *rsa.PrivateKey
}

func newFCM(env *config.Env) *fcm {
	path := env.String("FIREBASE_CREDENTIALS", "")
	if path == "" {
		return &fcm{loadErr: errNotConfigured}
	}
	account, err := loadServiceAccount(path)
	if err != nil {
		return &fcm{loadErr: err}
	}

	return &fcm{account: account}
}

func loadServiceAccount(path string) (*serviceAccount, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("push: read FIREBASE_CREDENTIALS: %w", err)
	}
	var account serviceAccount
	if err := json.Unmarshal(data, &account); err != nil {
		return nil, fmt.Errorf("push: FIREBASE_CREDENTIALS is not a service account JSON: %w", err)
	}
	block, _ := pem.Decode([]byte(account.PrivateKey))
	if block == nil {
		return nil, errors.New("push: the service account has no private key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("push: service account key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("push: the service account key is not RSA")
	}
	account.key = key
	if account.TokenURI == "" {
		account.TokenURI = "https://oauth2.googleapis.com/token"
	}

	return &account, nil
}

func (f *fcm) send(ctx context.Context, token string, message Message) error {
	if f.account == nil {
		return f.loadErr
	}
	access, err := f.accessToken(ctx)
	if err != nil {
		return err
	}

	data := map[string]string{"link": message.Link, "title": message.Title, "body": message.Body}
	android := map[string]any{"priority": "high", "notification": map[string]any{"channel_id": "avisos"}}
	apns := map[string]any{"payload": map[string]any{"aps": map[string]any{"sound": "default"}}}
	if message.Tag != "" {
		data["tag"] = message.Tag
		android["notification"].(map[string]any)["tag"] = message.Tag
		apns["payload"].(map[string]any)["aps"].(map[string]any)["thread-id"] = message.Tag
	}
	body := map[string]any{"message": map[string]any{
		"token":        token,
		"notification": map[string]string{"title": message.Title, "body": message.Body},
		"data":         data,
		"android":      android,
		"apns":         apns,
	}}
	endpoint := fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", url.PathEscape(f.account.ProjectID))
	response, err := httpclient.Token(access).AcceptJSON().JSON(body).Post(ctx, endpoint)
	if err != nil {
		return err
	}
	if response.Successful() {
		return nil
	}
	// Un token que FCM ya no reconoce: la app se desinstaló o el token cambió.
	text := response.Text()
	if response.Status == http.StatusNotFound || strings.Contains(text, "UNREGISTERED") ||
		(response.Status == http.StatusBadRequest && strings.Contains(text, "registration token")) {
		return errGone
	}

	return fmt.Errorf("push: fcm answered %d: %s", response.Status, text)
}

// accessToken pide un token OAuth con un JWT firmado por la cuenta de
// servicio, y lo reusa hasta un minuto antes de vencer.
func (f *fcm) accessToken(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.token != "" && time.Now().Before(f.expires.Add(-time.Minute)) {
		return f.token, nil
	}

	now := time.Now()
	assertion, err := signRS256(f.account.key, map[string]any{
		"iss":   f.account.ClientEmail,
		"scope": "https://www.googleapis.com/auth/firebase.messaging",
		"aud":   f.account.TokenURI,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	})
	if err != nil {
		return "", err
	}
	type tokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	token, err := httpclient.Form(url.Values{
		"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion":  {assertion},
	}).EnsureSuccessful().PostJSON[tokenResponse](ctx, f.account.TokenURI)
	if err != nil {
		return "", fmt.Errorf("push: fcm access token: %w", err)
	}
	f.token = token.AccessToken
	f.expires = now.Add(time.Duration(token.ExpiresIn) * time.Second)

	return f.token, nil
}

func signRS256(key *rsa.PrivateKey, claims map[string]any) (string, error) {
	signingInput, err := jwtSigningInput("RS256", claims)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}

	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func jwtSigningInput(alg string, claims map[string]any) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": alg, "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload), nil
}
