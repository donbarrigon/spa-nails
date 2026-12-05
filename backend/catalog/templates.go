package catalog

import "app/models"

// Template es una plantilla de secciones para crear un servicio. No se
// guarda: el editor la precarga y el encargado la completa.
type Template struct {
	Key      string           `json:"key"`
	Name     string           `json:"name"`
	Sections []models.Section `json:"sections"`
}

func Templates() []Template {
	process := models.Section{Type: models.SectionProcess, Title: "Así lo hacemos"}
	aftercare := models.Section{Type: models.SectionAftercare}

	return []Template{
		{"basic", "Servicio básico", []models.Section{process, aftercare}},
		{"with_extras", "Servicio con extras", []models.Section{
			process,
			{Type: models.SectionExtras, Title: "Agrégale"},
			aftercare,
			{Type: models.SectionRecommended, Title: "También te puede gustar"},
		}},
		{"treatment", "Tratamiento", []models.Section{
			{Type: models.SectionIncludes},
			process,
			{Type: models.SectionWarnings},
			aftercare,
		}},
		{"blank", "En blanco", []models.Section{}},
	}
}

// FindTemplate es la plantilla key; sin ella, la en blanco.
func FindTemplate(key string) Template {
	for _, template := range Templates() {
		if template.Key == key {
			return template
		}
	}

	return Template{Key: "blank", Name: "En blanco", Sections: []models.Section{}}
}

// BlankSections son una sección vacía de cada tipo que se puede agregar en el
// editor. La galería espera la subida de imágenes.
func BlankSections() []models.Section {
	return []models.Section{
		{Type: models.SectionProcess, Title: "Así lo hacemos"},
		{Type: models.SectionExtras, Title: "Agrégale"},
		{Type: models.SectionRecommended, Title: "También te puede gustar"},
		{Type: models.SectionIncludes},
		{Type: models.SectionAftercare},
		{Type: models.SectionWarnings},
		{Type: models.SectionFAQ},
		{Type: models.SectionText},
	}
}
