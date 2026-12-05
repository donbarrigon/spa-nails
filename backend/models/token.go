package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// MaxCodeAttempts son los intentos por código de 6 dígitos (1 en 200.000 de
// adivinarlo). Agotados, hay que pedir uno nuevo.
const MaxCodeAttempts = 5

type TokenType string

const (
	// TokenVerifyEmail es el enlace para confirmar el correo.
	TokenVerifyEmail TokenType = "verify_email"
	// TokenResetPassword es el enlace por correo para cambiar la contraseña.
	TokenResetPassword TokenType = "reset_password"
	// TokenVerifyPhone es el código por WhatsApp para confirmar el teléfono.
	TokenVerifyPhone TokenType = "verify_phone"
	// TokenResetPasswordCode es el código por WhatsApp para cambiar la
	// contraseña. Va aparte de TokenResetPassword para que nunca se valide
	// solo por su hash, sin el usuario: 6 dígitos se adivinan.
	TokenResetPasswordCode TokenType = "reset_password_code"
	// TokenSecondFactor es el código del segundo paso (correo o WhatsApp).
	TokenSecondFactor TokenType = "second_factor"
	// TokenLoginChallenge es un login a medio camino: el primer paso salió
	// bien y falta el código TokenSecondFactor.
	TokenLoginChallenge TokenType = "login_challenge"
	// TokenLoginCode es el código por WhatsApp para entrar sin contraseña.
	TokenLoginCode TokenType = "login_code"
	// TokenChangeEmail es el enlace al correo nuevo para confirmar el cambio.
	TokenChangeEmail TokenType = "change_email"
	// TokenChangePhone es el código al teléfono nuevo para confirmar el cambio.
	TokenChangePhone TokenType = "change_phone"
	// TokenRevertEmail es el enlace al correo anterior para deshacer el cambio.
	TokenRevertEmail TokenType = "revert_email"
	// TokenRevertPhone es el enlace al teléfono anterior para deshacer el cambio.
	TokenRevertPhone TokenType = "revert_phone"
)

// TokenData es lo que cada tipo de token necesita recordar.
type TokenData struct {
	// Email y Phone son a donde se envió: si el usuario los cambia, el token
	// ya no sirve.
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
	// Remember, Method, Resends y FirstFactor son del login en dos pasos.
	Remember    bool            `json:"remember,omitempty"`
	Method      TwoFactorMethod `json:"method,omitempty"`
	Resends     int             `json:"resends,omitempty"`
	FirstFactor string          `json:"first_factor,omitempty"`
}

// Token es un enlace o código de un solo uso. Solo se guarda el SHA-256: el
// valor en claro va únicamente en el correo o el WhatsApp.
type Token struct {
	ID        int64              `json:"id"`
	UserID    int64              `json:"user_id"`
	TokenType TokenType          `json:"token_type"`
	TokenHash string             `json:"-"`
	Data      db.JSON[TokenData] `json:"data"`
	Attempts  int                `json:"attempts" db:",default"`
	ExpiresAt time.Time          `json:"expires_at"`
	CreatedAt time.Time          `json:"created_at"`
}

var (
	errInvalidToken = web.Errorf(http.StatusNotFound, "El enlace no es válido o ya venció.")
	errInvalidCode  = web.Errorf(http.StatusNotFound, "El código no es válido o ya venció.")
	errTooManyCodes = web.Errorf(http.StatusTooManyRequests, "Demasiados intentos, pide un código nuevo.")
)

// IssueLink crea un token para un enlace (32 bytes aleatorios en hex) y
// devuelve el valor en claro. Reemplaza al anterior del mismo tipo.
func IssueLink(ctx context.Context, userID int64, kind TokenType, data TokenData, ttl time.Duration) (string, error) {
	plain := newLink()
	if err := forget(ctx, userID, kind); err != nil {
		return "", err
	}

	return plain, issue(ctx, userID, kind, plain, data, ttl)
}

// IssueExtraLink es IssueLink sin borrar los anteriores del mismo tipo. Es
// para deshacer un cambio: con dos cambios seguidos, el enlace enviado a cada
// dirección anterior debe seguir sirviendo.
func IssueExtraLink(ctx context.Context, userID int64, kind TokenType, data TokenData, ttl time.Duration) (string, error) {
	plain := newLink()

	return plain, issue(ctx, userID, kind, plain, data, ttl)
}

// Forget borra el token vigente de ese tipo, ej. al cancelar un cambio de correo.
func Forget(ctx context.Context, userID int64, kind TokenType) error {
	return forget(ctx, userID, kind)
}

// IssueCode crea un código de 6 dígitos y lo devuelve en claro. Reemplaza al
// anterior del mismo tipo.
func IssueCode(ctx context.Context, userID int64, kind TokenType, data TokenData, ttl time.Duration) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	plain := fmt.Sprintf("%06d", n.Int64())
	if err := forget(ctx, userID, kind); err != nil {
		return "", err
	}

	return plain, issue(ctx, userID, kind, plain, data, ttl)
}

// FindLink busca un token de enlace vigente sin gastarlo.
func FindLink(ctx context.Context, kind TokenType, plain string) (Token, error) {
	token, err := model.Query[Token]().
		WhereEq("token_type", kind).
		WhereEq("token_hash", hashToken(plain)).
		WhereGt("expires_at", date.Now(ctx)).
		First(ctx)
	if db.IsNotFound(err) {
		return token, errInvalidToken
	}

	return token, err
}

// ConsumeLink valida y gasta un token de enlace.
func ConsumeLink(ctx context.Context, kind TokenType, plain string) (Token, error) {
	token, err := FindLink(ctx, kind, plain)
	if err != nil {
		return token, err
	}
	if err := spend(ctx, token, errInvalidToken); err != nil {
		return token, err
	}

	return token, nil
}

// ConsumeCode valida y gasta un código de 6 dígitos del usuario.
//
// Se filtra por usuario porque 6 dígitos se repiten entre usuarios. El intento
// se cuenta con un UPDATE atómico antes de comparar, así ni con requests en
// paralelo se prueban más de MaxCodeAttempts códigos.
func ConsumeCode(ctx context.Context, userID int64, kind TokenType, plain string) (Token, error) {
	live := model.Query[Token]().
		WhereEq("user_id", userID).
		WhereEq("token_type", kind).
		WhereGt("expires_at", date.Now(ctx))

	counted, err := live.WhereLt("attempts", MaxCodeAttempts).Increment(ctx, "attempts", 1)
	if err != nil {
		return Token{}, err
	}
	if counted == 0 {
		return Token{}, errInvalidCode
	}

	token, err := live.First(ctx)
	if db.IsNotFound(err) {
		return token, errInvalidCode
	}
	if err != nil {
		return token, err
	}

	if subtle.ConstantTimeCompare([]byte(token.TokenHash), []byte(hashToken(plain))) != 1 {
		if token.Attempts >= MaxCodeAttempts {
			return token, errTooManyCodes
		}
		return token, errInvalidCode
	}
	if err := spend(ctx, token, errInvalidCode); err != nil {
		return token, err
	}

	return token, nil
}

// CountAttempt cuenta un intento sobre token, para los códigos que no viven
// en tokens (los de la app de autenticación se prueban contra el challenge del
// login). Agotados los MaxCodeAttempts falla con 429.
func CountAttempt(ctx context.Context, token Token) error {
	counted, err := model.Query[Token]().
		WhereEq("id", token.ID).
		WhereLt("attempts", MaxCodeAttempts).
		Increment(ctx, "attempts", 1)
	if err != nil {
		return err
	}
	if counted == 0 {
		return errTooManyCodes
	}

	return nil
}

// PruneTokens borra los tokens vencidos.
func PruneTokens(ctx context.Context) error {
	_, err := model.Query[Token]().WhereLe("expires_at", date.Now(ctx)).Delete(ctx)

	return err
}

func forget(ctx context.Context, userID int64, kind TokenType) error {
	_, err := model.Query[Token]().WhereEq("user_id", userID).WhereEq("token_type", kind).Delete(ctx)

	return err
}

func issue(ctx context.Context, userID int64, kind TokenType, plain string, data TokenData, ttl time.Duration) error {
	now := date.Now(ctx)
	token := Token{
		UserID:    userID,
		TokenType: kind,
		TokenHash: hashToken(plain),
		Data:      db.NewJSON(data),
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}

	return model.Create(ctx, &token)
}

// spend borra el token: si dos requests correctos llegan a la vez, solo el
// que lo borra lo gasta.
func spend(ctx context.Context, token Token, gone error) error {
	deleted, err := model.Query[Token]().WhereEq("id", token.ID).Delete(ctx)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return gone
	}

	return nil
}

// LinkPattern es el formato de un token de enlace, para validarlo.
const LinkPattern = `^[0-9a-f]{64}$`

func newLink() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)

	return hex.EncodeToString(bytes)
}

func hashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
