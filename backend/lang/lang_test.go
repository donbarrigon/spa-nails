package lang

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Si una actualización de go.laravel.com agrega o cambia una plantilla, este
// test dice cuál falta traducir.
func TestEveryFrameworkTemplateIsTranslated(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "go.laravel.com").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	src, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(out)), "validation", "messages.go"))
	if err != nil {
		t.Fatal(err)
	}
	table := regexp.MustCompile(`(?s)var messages = map\[string\]string\{(.*?)\n\}`).FindSubmatch(src)
	if table == nil {
		t.Fatal("no se encontró la tabla messages en validation/messages.go")
	}
	entries := regexp.MustCompile(`"[^"]+":\s*"([^"]+)"`).FindAllSubmatch(table[1], -1)
	if len(entries) < 100 {
		t.Fatalf("solo se leyeron %d plantillas", len(entries))
	}
	for _, e := range entries {
		if _, ok := validation[string(e[1])]; !ok {
			t.Errorf("falta traducir %q", e[1])
		}
	}
}

func TestTranslate(t *testing.T) {
	cases := map[string]string{
		"The email field is required.":                            "El campo correo electrónico es obligatorio.",
		"The first name field is required.":                       "El campo first name es obligatorio.",
		"The name field must not be greater than 255 characters.": "El campo nombre no puede tener más de 255 caracteres.",
		"The age field must be between 18 and 99.":                "El campo age debe estar entre 18 y 99.",
		"The extras.0.price field must be at least 0.5.":          "El campo extras.0.price debe ser al menos 0.5.",
		"The password field confirmation does not match.":         "La confirmación del campo contraseña no coincide.",
		"The phone field is required when email is not present.":  "El campo teléfono es obligatorio cuando no se envía correo electrónico.",
		"The selected service is invalid.":                        "El valor elegido en service no es válido.",
		"The email has already been taken.":                       "El valor de correo electrónico ya está en uso.",
		"The email field is required. (and 1 more error)":         "El campo correo electrónico es obligatorio. (y 1 error más)",
		"The email field is required. (and 3 more errors)":        "El campo correo electrónico es obligatorio. (y 3 errores más)",
		"The password field must not be greater than 72 bytes.":   "El campo contraseña no puede tener más de 72 bytes.",
		"Unauthenticated.":                                        "No has iniciado sesión.",
		"Page Expired":                                            "La página expiró. Recárgala y vuelve a intentarlo",
		"Ya escrito en español.":                                  "Ya escrito en español.",
	}
	for en, want := range cases {
		if got := Translate(en); got != want {
			t.Errorf("Translate(%q)\n got  %q\n want %q", en, got, want)
		}
	}
}

func TestAttributesWithIndexes(t *testing.T) {
	Attributes["extras.*.price"] = "precio del extra"
	defer delete(Attributes, "extras.*.price")

	got := Translate("The extras.0.price field must be at least 1.")
	if want := "El campo precio del extra debe ser al menos 1."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRespondKeepsTheRestOfTheJSON(t *testing.T) {
	body, ok := translateMessage([]byte(`{"message":"Not Found","errors":{"a":["x"]}}`))
	if !ok || string(body) != `{"message":"No encontrado","errors":{"a":["x"]}}` {
		t.Errorf("got %s, %v", body, ok)
	}
	if _, ok := translateMessage([]byte(`{"message":"propio"}`)); ok {
		t.Error("un mensaje que no es de Laravel no debe reescribir el cuerpo")
	}
}
