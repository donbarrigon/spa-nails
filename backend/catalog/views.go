package catalog

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"

	"app/models"
)

// Backgrounds son los fondos de la paleta, en el orden del editor.
var Backgrounds = []Option{
	{string(models.BackgroundRose), "Rosa"},
	{string(models.BackgroundNude), "Nude"},
	{string(models.BackgroundLilac), "Lila"},
	{string(models.BackgroundMint), "Menta"},
	{string(models.BackgroundGold), "Dorado"},
}

type Option struct {
	Value, Label string
}

func badgeLabel(badge *models.Badge) string {
	if badge == nil {
		return ""
	}
	switch *badge {
	case models.BadgeNew:
		return "Nuevo"
	case models.BadgePopular:
		return "Popular"
	}

	return ""
}

// CardView es una tarjeta del catálogo lista para pintar.
type CardView struct {
	ID               string
	Name             string
	ShortDescription string
	Price            string
	Duration         string
	Category         string
	// Background es la clase del fondo (rose, nude...).
	Background string
	ImageURL   string
	Badge      string
	Featured   bool
	HasExtras  bool
	// OldPrice es el precio tachado si hay promoción ("" = sin promoción).
	OldPrice   string
	PromoTitle string
}

func NewCard(id int64, content models.ServiceContent) CardView {
	card := CardView{
		ID:               strconv.FormatInt(id, 10),
		Name:             content.Name,
		ShortDescription: content.ShortDescription,
		Price:            Money(content.Price),
		Duration:         Duration(content.DurationMin),
		Category:         content.Category,
		Background:       string(content.Card.Background),
		Badge:            badgeLabel(content.Card.Badge),
		Featured:         content.Card.Featured,
	}
	if content.Card.Image != nil {
		card.ImageURL = models.PublicURL(*content.Card.Image)
	}
	for _, extra := range content.Extras {
		card.HasExtras = card.HasExtras || extra.Active
	}

	return card
}

// PublishedCards son las tarjetas de lo publicado de services.
func PublishedCards(services []models.Service) []CardView {
	var cards []CardView
	for _, service := range services {
		if service.Published != nil {
			cards = append(cards, NewCard(service.ID, service.Published.V))
		}
	}

	return cards
}

// DetailView es el detalle de un servicio. La página pública y la vista
// previa del dashboard lo pintan igual.
type DetailView struct {
	Card     CardView
	Sections []SectionView
	// PageBackground es la clase del color de fondo de la página ("" = el
	// normal) y PageImageURL su imagen, que gana sobre el color.
	PageBackground string
	PageImageURL   string
}

// SectionView es una sección lista para pintar. Kind es su tipo.
type SectionView struct {
	Kind  models.SectionType
	Title string
	Items []string
	// OtherItems es "No incluye" en la sección de incluye.
	OtherItems []string
	// Paragraphs son los de cuidados.
	Paragraphs []string
	// HTML es el texto libre: Markdown limitado ya escapado.
	HTML   template.HTML
	Facts  []string
	FAQ    []models.FAQItem
	Extras []ExtraView
	Cards  []CardView
}

type ExtraView struct {
	Name, Description, Price, Duration string
}

// NewDetail arma el detalle. extras son los del catálogo que siguen activos
// (los que faltan no se muestran); recommended, los servicios publicados que
// se pueden recomendar.
func NewDetail(id int64, content models.ServiceContent, extras []models.Extra, recommended []models.Service) DetailView {
	var extraViews []ExtraView
	for _, offered := range content.Extras {
		if !offered.Active {
			continue
		}
		for _, extra := range extras {
			if extra.ID == int64(offered.ExtraID) && extra.Active {
				extraViews = append(extraViews, ExtraView{
					Name:        extra.Name,
					Description: extra.Description,
					Price:       Money(offered.Price),
					Duration:    "+" + Duration(offered.DurationMin),
				})
			}
		}
	}

	detail := DetailView{Card: NewCard(id, content)}
	if background := content.Card.PageBackground; background != nil {
		detail.PageBackground = string(*background)
	}
	if image := content.Card.PageImage; image != nil {
		detail.PageImageURL = models.PublicURL(*image)
	}
	detail.Card.HasExtras = len(extraViews) > 0
	extrasShown := false

	for _, section := range content.Sections {
		view := SectionView{Kind: section.Type}
		switch section.Type {
		case models.SectionProcess:
			view.Title, view.Items = section.Title, section.Steps
		case models.SectionExtras:
			// Solo la primera sección de extras los muestra.
			if extrasShown || len(extraViews) == 0 {
				continue
			}
			view.Title, view.Extras, extrasShown = section.Title, extraViews, true
		case models.SectionRecommended:
			view.Title = section.Title
			for _, id := range section.ServiceIDs {
				for _, service := range recommended {
					if service.ID == int64(id) && service.Published != nil {
						view.Cards = append(view.Cards, NewCard(service.ID, service.Published.V))
					}
				}
			}
			if len(view.Cards) == 0 {
				continue
			}
		case models.SectionIncludes:
			view.Title, view.Items, view.OtherItems = "Qué incluye", section.Included, section.Excluded
		case models.SectionAftercare:
			view.Title, view.Paragraphs = "Cuidados", Paragraphs(section.Text)
			if section.LastsDays != nil {
				view.Facts = append(view.Facts, fmt.Sprintf("Dura hasta %d días", *section.LastsDays))
			}
			if section.TouchUpDays != nil {
				view.Facts = append(view.Facts, fmt.Sprintf("Retoque cada %d días", *section.TouchUpDays))
			}
		case models.SectionWarnings:
			view.Title, view.Items = "Antes de reservar", section.Items
		case models.SectionFAQ:
			view.Title, view.FAQ = "Preguntas frecuentes", section.FAQ
		case models.SectionText:
			view.Title, view.HTML = section.Title, Markdown(section.Text)
		default:
			continue
		}
		detail.Sections = append(detail.Sections, view)
	}

	return detail
}

// Paragraphs parte el texto en párrafos por las líneas en blanco.
func Paragraphs(text string) []string {
	var out []string
	for _, paragraph := range strings.Split(text, "\n\n") {
		if paragraph = Squish(paragraph); paragraph != "" {
			out = append(out, paragraph)
		}
	}

	return out
}

// Money es un precio en pesos: 45000 → "$45.000".
func Money(pesos int64) string {
	sign := ""
	if pesos < 0 {
		sign, pesos = "-", -pesos
	}
	digits := strconv.FormatInt(pesos, 10)

	var out strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteByte('.')
		}
		out.WriteRune(digit)
	}

	return sign + "$" + out.String()
}

// Duration son minutos legibles: 45 → "45 min", 90 → "1 h 30 min", 120 → "2 h".
func Duration(minutes int) string {
	hours, rest := minutes/60, minutes%60
	switch {
	case hours == 0:
		return fmt.Sprintf("%d min", rest)
	case rest == 0:
		return fmt.Sprintf("%d h", hours)
	}

	return fmt.Sprintf("%d h %d min", hours, rest)
}
