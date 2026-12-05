package catalog

import (
	"html/template"
	"regexp"
	"strings"
)

var (
	bold   = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	italic = regexp.MustCompile(`\*([^*\n]+)\*`)
)

// Markdown pinta el texto libre de un servicio con Markdown limitado:
// párrafos separados por una línea en blanco, listas con "- " al inicio de
// la línea, **negrita** y *cursiva*. Nunca deja pasar HTML: todo se escapa
// antes de dar formato.
func Markdown(text string) template.HTML {
	var out strings.Builder
	for _, block := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
		var lines []string
		for _, line := range strings.Split(block, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				lines = append(lines, line)
			}
		}
		if len(lines) == 0 {
			continue
		}

		if isList(lines) {
			out.WriteString("<ul>")
			for _, line := range lines {
				out.WriteString("<li>" + inline(strings.TrimSpace(line[2:])) + "</li>")
			}
			out.WriteString("</ul>")
			continue
		}

		formatted := make([]string, len(lines))
		for i, line := range lines {
			formatted[i] = inline(line)
		}
		out.WriteString("<p>" + strings.Join(formatted, "<br>") + "</p>")
	}

	return template.HTML(out.String())
}

func isList(lines []string) bool {
	for _, line := range lines {
		if !strings.HasPrefix(line, "- ") {
			return false
		}
	}

	return true
}

func inline(line string) string {
	line = template.HTMLEscapeString(line)
	line = bold.ReplaceAllString(line, "<strong>$1</strong>")

	return italic.ReplaceAllString(line, "<em>$1</em>")
}
