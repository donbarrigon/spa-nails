package push

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"math/big"
	"strings"
	"testing"
)

// TestEncryptDecryptsLikeABrowser descifra el aviso como lo hace el
// navegador (RFC 8291), con su llave privada y su secreto auth.
func TestEncryptDecryptsLikeABrowser(t *testing.T) {
	browser, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)
	p256dh := base64.RawURLEncoding.EncodeToString(browser.PublicKey().Bytes())

	body, err := encrypt([]byte(`{"title":"Hola"}`), p256dh, base64.RawURLEncoding.EncodeToString(auth))
	if err != nil {
		t.Fatal(err)
	}

	salt := body[:16]
	if rs := binary.BigEndian.Uint32(body[16:20]); rs != recordSize {
		t.Fatalf("record size = %d", rs)
	}
	idLen := int(body[20])
	serverPublic, err := ecdh.P256().NewPublicKey(body[21 : 21+idLen])
	if err != nil {
		t.Fatal(err)
	}
	shared, err := browser.ECDH(serverPublic)
	if err != nil {
		t.Fatal(err)
	}
	info := "WebPush: info\x00" + string(browser.PublicKey().Bytes()) + string(serverPublic.Bytes())
	ikm, _ := hkdf.Key(sha256.New, shared, auth, info, 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, body[21+idLen:], nil)
	if err != nil {
		t.Fatalf("the browser could not decrypt: %v", err)
	}
	if got := string(plain); got != "{\"title\":\"Hola\"}\x02" {
		t.Errorf("decrypted %q", got)
	}
}

func TestVAPIDTokenIsSignedWithThePublicKey(t *testing.T) {
	public, private, err := GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	key, err := parseVAPIDKey(public, private)
	if err != nil {
		t.Fatal(err)
	}
	w := &webPush{publicKey: public, privateKey: key, subject: "mailto:spa@example.com"}

	token, err := w.vapidToken("https://fcm.googleapis.com")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(token, ".")
	signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r, s := new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])
	if !ecdsa.Verify(&key.PublicKey, digest[:], r, s) {
		t.Error("the VAPID signature does not verify")
	}
}

func TestParseVAPIDKeyRejectsAMismatchedPair(t *testing.T) {
	public, _, _ := GenerateVAPIDKeys()
	_, other, _ := GenerateVAPIDKeys()
	if _, err := parseVAPIDKey(public, other); err == nil {
		t.Error("a private key from another pair was accepted")
	}
}
