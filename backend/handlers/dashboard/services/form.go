package services

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/catalog"
	"app/models"
)

var backgrounds = []models.Background{
	models.BackgroundRose, models.BackgroundNude, models.BackgroundLilac, models.BackgroundMint, models.BackgroundGold,
}

const (
	maxSections    = 15
	maxExtras      = 30
	maxItems       = 20
	maxRecommended = 6
)

// Draft es el borrador de un servicio. Las imágenes del banner y del fondo
// de la página no vienen aquí: se suben aparte (handlers/dashboard/serviceimages).
type Draft struct {
	Name             string            `json:"name"`
	ShortDescription string            `json:"short_description"`
	Price            int64             `json:"price"`
	TaxRate          int               `json:"tax_rate"`
	DurationMin      int               `json:"duration_min"`
	Category         string            `json:"category"`
	Background       models.Background `json:"background"`
	Badge            *models.Badge     `json:"badge"`
	Featured         bool              `json:"featured"`
	// PageBackground es el color del fondo de la página; null = el normal.
	PageBackground *models.Background `json:"page_background"`
	Extras         []ServiceExtra     `json:"extras"`
	Sections       []Section          `json:"sections"`
	Active         bool               `json:"active"`
}

func (f *Draft) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(60)),
		rule.Field(&f.ShortDescription, rule.Required, rule.Max(160)),
		rule.Field(&f.Price, rule.Between(0, catalog.MaxPrice)),
		rule.Field(&f.TaxRate, rule.In(models.TaxRates...).Message("El IVA es 0, 5 o 19 %.")),
		rule.Field(&f.DurationMin, rule.Between(5, catalog.MaxDuration)),
		rule.Field(&f.Category, rule.Required, rule.Max(40)),
		rule.Field(&f.Background, rule.Required, rule.In(backgrounds...)),
		rule.Field(&f.PageBackground, rule.In(backgrounds...)),
		rule.Field(&f.Badge, rule.In(models.BadgeNew, models.BadgePopular)),
		rule.Field(&f.Extras, rule.Max(maxExtras)),
		rule.Field(&f.Sections, rule.Max(maxSections)),
	)
}

// Section es una sección como llega del editor. Items son textos en warnings
// y {question, answer} en faq.
type Section struct {
	Type        models.SectionType `json:"type"`
	Title       string             `json:"title"`
	Steps       []string           `json:"steps"`
	ServiceIDs  []models.ID        `json:"service_ids"`
	Included    []string           `json:"included"`
	Excluded    []string           `json:"excluded"`
	Text        string             `json:"text"`
	Body        string             `json:"body"`
	LastsDays   *int               `json:"lasts_days"`
	TouchUpDays *int               `json:"touch_up_days"`
	Items       []any              `json:"items"`
}

func (s *Section) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Type, rule.Required, rule.In(
			models.SectionProcess, models.SectionExtras, models.SectionRecommended, models.SectionIncludes,
			models.SectionAftercare, models.SectionWarnings, models.SectionFAQ, models.SectionGallery, models.SectionText,
		).Message("Este tipo de sección no existe.")),
	)
}

// section es la sección del modelo, sin espacios de más.
func (s *Section) section() models.Section {
	out := models.Section{
		Type:        s.Type,
		Title:       catalog.Squish(s.Title),
		Steps:       squishAll(s.Steps),
		ServiceIDs:  s.ServiceIDs,
		Included:    squishAll(s.Included),
		Excluded:    squishAll(s.Excluded),
		Text:        strings.TrimSpace(s.Text + s.Body),
		LastsDays:   s.LastsDays,
		TouchUpDays: s.TouchUpDays,
	}
	for _, item := range s.Items {
		switch item := item.(type) {
		case string:
			out.Items = append(out.Items, catalog.Squish(item))
		case map[string]any:
			question, _ := item["question"].(string)
			answer, _ := item["answer"].(string)
			out.FAQ = append(out.FAQ, models.FAQItem{Question: catalog.Squish(question), Answer: strings.TrimSpace(answer)})
		}
	}

	return out
}

func squishAll(items []string) []string {
	for i := range items {
		items[i] = catalog.Squish(items[i])
	}

	return items
}

// ServiceExtra es un extra que ofrece el servicio.
type ServiceExtra struct {
	ExtraID     models.ID `json:"extra_id"`
	Price       int64     `json:"price"`
	DurationMin int       `json:"duration_min"`
	Active      bool      `json:"active"`
}

func (e *ServiceExtra) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.ExtraID, rule.Required),
		rule.Field(&e.Price, rule.Between(0, catalog.MaxPrice).Message("El precio no es válido.")),
		rule.Field(&e.DurationMin, rule.Between(0, catalog.MaxDuration).Message("La duración es muy larga.")),
	)
}

// content es el contenido del borrador, sin espacios de más. Las imágenes
// salen de current, la tarjeta que ya tenía el servicio.
func (f *Draft) content(current models.Card) models.ServiceContent {
	extras := make([]models.ServiceExtra, len(f.Extras))
	for i, e := range f.Extras {
		extras[i] = models.ServiceExtra(e)
	}
	sections := []models.Section{}
	for _, section := range f.Sections {
		sections = append(sections, section.section())
	}

	return models.ServiceContent{
		Name:             catalog.Squish(f.Name),
		ShortDescription: catalog.Squish(f.ShortDescription),
		Price:            f.Price,
		TaxRate:          f.TaxRate,
		DurationMin:      f.DurationMin,
		Category:         str.Title(catalog.Squish(f.Category)),
		Card: models.Card{
			Image:          current.Image,
			Background:     f.Background,
			Badge:          f.Badge,
			Featured:       f.Featured,
			PageImage:      current.PageImage,
			PageBackground: f.PageBackground,
		},
		Extras:   extras,
		Sections: sections,
		Active:   f.Active,
	}
}

// check revisa lo que las reglas no pueden: los extras repetidos, las
// secciones de cada tipo y que los extras y recomendados existan. self es el
// servicio que se edita (0 al crear). Los errores van con la ruta del campo,
// ej. sections.2.steps.
func (f *Draft) check(ctx context.Context, self int64) (validation.Errors, error) {
	var invalid validation.Errors

	seen := map[models.ID]bool{}
	var extraIDs []models.ID
	for i, extra := range f.Extras {
		if seen[extra.ExtraID] {
			invalid.Add(fmt.Sprintf("extras.%d.extra_id", i), "Este extra está repetido.")
		}
		seen[extra.ExtraID] = true
		extraIDs = append(extraIDs, extra.ExtraID)
	}
	if found, err := count[models.Extra](ctx, extraIDs); err != nil {
		return nil, err
	} else if found != len(extraIDs) {
		invalid.Add("extras", "Algunos extras ya no existen.")
	}

	var recommended []models.ID
	for i, input := range f.Sections {
		section := input.section()
		checkSection(&invalid, fmt.Sprintf("sections.%d", i), section)
		if section.Type == models.SectionFAQ && len(section.FAQ) != len(input.Items) {
			invalid.Add(fmt.Sprintf("sections.%d.items", i), "Cada pregunta necesita su respuesta.")
		}
		if section.Type == models.SectionExtras && len(f.Extras) == 0 {
			invalid.Add("extras", "Agrega al menos un extra o quita la sección de extras.")
		}
		recommended = append(recommended, section.ServiceIDs...)
	}
	slices.Sort(recommended)
	recommended = slices.Compact(recommended)
	if self != 0 && slices.Contains(recommended, models.ID(self)) {
		invalid.Add("sections", "Un servicio no se puede recomendar a sí mismo.")
	}
	if found, err := count[models.Service](ctx, recommended); err != nil {
		return nil, err
	} else if found != len(recommended) {
		invalid.Add("sections", "Algunos servicios recomendados ya no existen.")
	}

	return invalid, nil
}

// count cuenta cuántos de ids existen sin borrar.
func count[T any](ctx context.Context, ids []models.ID) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	found, err := model.Query[T]().WhereIn("id", ids).Count(ctx)

	return int(found), err
}

const (
	titleMessage = "Escribe un título de máximo 60 caracteres."
	listMessage  = "Agrega entre 1 y 20 elementos."
	itemMessage  = "Cada elemento debe tener entre 1 y %d caracteres."
)

// checkSection revisa una sección; at es su ruta (sections.2).
func checkSection(invalid *validation.Errors, at string, s models.Section) {
	check := func(ok bool, field, message string) {
		if !ok {
			invalid.Add(at+"."+field, message)
		}
	}
	title := between(s.Title, 1, 60)

	switch s.Type {
	case models.SectionProcess:
		check(title, "title", titleMessage)
		check(listBetween(s.Steps, 1, maxItems), "steps", listMessage)
		check(itemsBetween(s.Steps, 200), "steps", fmt.Sprintf(itemMessage, 200))
	case models.SectionExtras:
		check(title, "title", titleMessage)
	case models.SectionRecommended:
		check(title, "title", titleMessage)
		unique := slices.Compact(slices.Sorted(slices.Values(s.ServiceIDs)))
		check(listBetween(s.ServiceIDs, 1, maxRecommended) && len(unique) == len(s.ServiceIDs),
			"service_ids", "Elige entre 1 y 6 servicios distintos.")
	case models.SectionIncludes:
		check(len(s.Included)+len(s.Excluded) > 0 && len(s.Included) <= maxItems && len(s.Excluded) <= maxItems,
			"included", "Agrega entre 1 y 20 elementos en al menos una lista.")
		check(itemsBetween(s.Included, 120) && itemsBetween(s.Excluded, 120), "included", fmt.Sprintf(itemMessage, 120))
	case models.SectionAftercare:
		check(between(s.Text, 1, 1000), "text", "Escribe las recomendaciones, máximo 1000 caracteres.")
		check(days(s.LastsDays), "lasts_days", "Escribe un número de días entre 1 y 365.")
		check(days(s.TouchUpDays), "touch_up_days", "Escribe un número de días entre 1 y 365.")
	case models.SectionWarnings:
		check(listBetween(s.Items, 1, maxItems), "items", listMessage)
		check(itemsBetween(s.Items, 200), "items", fmt.Sprintf(itemMessage, 200))
	case models.SectionFAQ:
		check(listBetween(s.FAQ, 1, maxItems), "items", listMessage)
		check(!slices.ContainsFunc(s.FAQ, func(item models.FAQItem) bool {
			return !between(item.Question, 1, 150) || !between(item.Answer, 1, 1000)
		}), "items", "Cada pregunta debe tener máximo 150 caracteres y una respuesta de máximo 1000.")
	case models.SectionGallery:
		check(false, "images", "La galería todavía no está disponible.")
	case models.SectionText:
		check(s.Title == "" || title, "title", titleMessage)
		check(between(s.Text, 1, 3000), "body", "Escribe el texto, máximo 3000 caracteres.")
	}
}

func between(s string, low, high int) bool {
	n := utf8.RuneCountInString(s)
	return n >= low && n <= high
}

func listBetween[T any](list []T, low, high int) bool {
	return len(list) >= low && len(list) <= high
}

func itemsBetween(items []string, high int) bool {
	return !slices.ContainsFunc(items, func(item string) bool { return !between(item, 1, high) })
}

func days(value *int) bool {
	return value == nil || (*value >= 1 && *value <= 365)
}
