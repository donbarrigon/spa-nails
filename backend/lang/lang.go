// Package lang pasa a español los mensajes que Laravel for Go escribe en
// inglés: los de validación, los de autenticación y autorización, y la
// frase de estado de las respuestas de error.
//
// Laravel no deja cambiar sus mensajes por defecto, así que lang reconoce
// cada uno por su plantilla en inglés y la cambia por la española. Un mensaje
// que no reconoce, como uno ya escrito en español con Message, queda igual.
//
// Se conecta en bootstrap/app.go:
//
//	Errors: web.Errors{Render: lang.Render, Respond: lang.Respond},
package lang

import (
	"bytes"
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"mime"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/web"
)

// Render traduce los errores de campo de una validación fallida antes de que
// Laravel arme la respuesta, así llegan en español tanto en el 422 en JSON
// como en los errores que se guardan en la sesión para un formulario.
func Render(r *web.Request, err error) *web.Response {
	if input, ok := errors.AsType[*web.InputError](err); ok {
		for _, field := range input.Fields {
			for i, message := range field.Messages {
				field.Messages[i] = Translate(message)
			}
		}
	}

	return nil
}

// Respond traduce el "message" de las respuestas de error en JSON, el único
// texto que Laravel arma después de Render.
func Respond(r *web.Request, res *web.Response, err error) *web.Response {
	media, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if len(res.Body) == 0 || media != "application/json" {
		return res
	}
	if body, ok := translateMessage(res.Body); ok {
		res.Body = body
	}

	return res
}

// translateMessage cambia el valor de "message" en un objeto JSON y deja el
// resto (errors, el orden de los campos) como estaba.
func translateMessage(body []byte) ([]byte, bool) {
	dec := jsontext.NewDecoder(bytes.NewReader(body))
	if dec.PeekKind() != '{' {
		return nil, false
	}

	var out bytes.Buffer
	enc := jsontext.NewEncoder(&out)
	changed := false
	tok, _ := dec.ReadToken()
	if enc.WriteToken(tok) != nil {
		return nil, false
	}
	for dec.PeekKind() != '}' {
		// Un Token deja de valer en la siguiente lectura: se escribe antes.
		name, err := dec.ReadToken()
		if err != nil {
			return nil, false
		}
		key := name.String()
		if enc.WriteToken(name) != nil {
			return nil, false
		}
		value, err := dec.ReadValue()
		if err != nil {
			return nil, false
		}
		var message string
		if key == "message" && value.Kind() == '"' && json.Unmarshal(value, &message) == nil {
			if es := Translate(message); es != message {
				changed = true
				if err := enc.WriteToken(jsontext.String(es)); err != nil {
					return nil, false
				}
				continue
			}
		}
		if enc.WriteValue(value) != nil {
			return nil, false
		}
	}
	tok, _ = dec.ReadToken()
	if !changed || enc.WriteToken(tok) != nil {
		return nil, false
	}

	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), true
}

// more es el final que Laravel agrega al mensaje de un 422 con varios errores.
var more = regexp.MustCompile(`^(.*) \(and (\d+) more errors?\)$`)

// Translate devuelve message en español, o message tal cual si no es uno de
// los mensajes de Laravel.
func Translate(message string) string {
	if m := more.FindStringSubmatch(message); m != nil {
		suffix := "errores"
		if m[2] == "1" {
			suffix = "error"
		}
		return fmt.Sprintf("%s (y %s %s más)", Translate(m[1]), m[2], suffix)
	}
	if es, ok := messages[message]; ok {
		return es
	}
	for _, t := range templates {
		if values := t.match(message); values != nil {
			return t.fill(values)
		}
	}

	return message
}

// placeholder encuentra los marcadores de una plantilla. :values va antes que
// :value para que no se lea como :value seguido de una "s".
var placeholder = regexp.MustCompile(`:(attribute|values|value|other|min|max|size|date|format|digits|decimal|encoding)\b`)

// numeric son los marcadores que siempre llevan un número. Restringirlos
// evita que "must be :size." reconozca cualquier "must be ...".
var numeric = []string{"min", "max", "size", "digits", "decimal"}

type template struct {
	pattern *regexp.Regexp
	names   []string
	es      string
	literal int
}

var templates = compile(validation)

// compile pasa cada plantilla en inglés a una expresión regular. Se prueban
// de la más larga a la más corta (sin contar los marcadores), así la más
// específica gana cuando dos reconocen el mismo mensaje.
func compile(table map[string]string) []template {
	out := make([]template, 0, len(table))
	for en, es := range table {
		t := template{es: es}
		var pattern strings.Builder
		pattern.WriteString("^")
		last := 0
		for _, loc := range placeholder.FindAllStringSubmatchIndex(en, -1) {
			literal := en[last:loc[0]]
			t.literal += len(literal)
			pattern.WriteString(regexp.QuoteMeta(literal))
			name := en[loc[2]:loc[3]]
			t.names = append(t.names, name)
			if slices.Contains(numeric, name) {
				pattern.WriteString(`(-?\d+(?:\.\d+)?)`)
			} else {
				pattern.WriteString(`(.+?)`)
			}
			last = loc[1]
		}
		t.literal += len(en) - last
		pattern.WriteString(regexp.QuoteMeta(en[last:]) + "$")
		t.pattern = regexp.MustCompile(pattern.String())
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b template) int {
		return cmp.Or(b.literal-a.literal, strings.Compare(a.pattern.String(), b.pattern.String()))
	})

	return out
}

func (t template) match(message string) map[string]string {
	m := t.pattern.FindStringSubmatch(message)
	if m == nil {
		return nil
	}
	values := map[string]string{}
	for i, name := range t.names {
		if _, seen := values[name]; !seen {
			values[name] = m[i+1]
		}
	}

	return values
}

func (t template) fill(values map[string]string) string {
	return placeholder.ReplaceAllStringFunc(t.es, func(token string) string {
		name := token[1:]
		value := values[name]
		switch name {
		case "attribute", "other", "date":
			return attribute(value)
		case "values":
			items := strings.Split(value, ", ")
			for i, item := range items {
				items[i] = attribute(item)
			}
			return strings.Join(items, ", ")
		}
		return value
	})
}

// index es un índice de lista en la ruta de un campo ("extras.0.price").
var index = regexp.MustCompile(`(^|\.)\d+(\.|$)`)

// attribute da el nombre en español de un campo según Attributes. Laravel
// escribe "first name" para first_name, así que se buscan las dos formas, y
// la ruta con * en lugar de cada índice.
func attribute(label string) string {
	snake := strings.ReplaceAll(label, " ", "_")
	wildcard := index.ReplaceAllString(snake, "$1*$2")
	wildcard = index.ReplaceAllString(wildcard, "$1*$2")
	for _, key := range []string{label, snake, wildcard} {
		if es, ok := Attributes[key]; ok {
			return es
		}
	}

	return label
}
