package models

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"time"

	"go.laravel.com/db"
)

// Service es un servicio del catálogo. Se edita Draft; al publicar se copia a
// Published, que es lo único que ve el cliente (nil = nunca publicado).
type Service struct {
	ID          int64                    `json:"id,string"`
	Draft       db.JSON[ServiceContent]  `json:"draft"`
	Published   *db.JSON[ServiceContent] `json:"published"`
	PublishedAt *time.Time               `json:"published_at"`
	// Position es el orden manual del catálogo, menor primero. Va fuera del
	// borrador: se reordena sin publicar.
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// HasUnpublishedChanges dice si el borrador es distinto de lo publicado.
func (s *Service) HasUnpublishedChanges() bool {
	return s.Published == nil || !reflect.DeepEqual(s.Published.V, s.Draft.V)
}

// MarshalJSON agrega has_unpublished_changes, que el dashboard muestra.
func (s Service) MarshalJSON() ([]byte, error) {
	type service Service

	return json.Marshal(struct {
		service
		HasUnpublishedChanges bool `json:"has_unpublished_changes"`
	}{service(s), s.HasUnpublishedChanges()})
}

// ServiceContent es todo lo que se edita y se publica de un servicio.
type ServiceContent struct {
	Name string `json:"name"`
	// ShortDescription es el texto de la tarjeta del catálogo.
	ShortDescription string `json:"short_description"`
	// Price va en pesos colombianos, sin decimales.
	Price int64 `json:"price"`
	// TaxRate es el porcentaje de IVA (TaxRates); solo se cobra con el IVA
	// encendido en la configuración.
	TaxRate     int            `json:"tax_rate"`
	DurationMin int            `json:"duration_min"`
	Category    string         `json:"category"`
	Card        Card           `json:"card"`
	Extras      []ServiceExtra `json:"extras"`
	// Sections es el cuerpo del detalle, en orden.
	Sections []Section `json:"sections"`
	// Active en false oculta el servicio del catálogo aunque esté publicado.
	Active bool `json:"active"`
}

// Card es cómo se ven la tarjeta del catálogo y la página del detalle: la
// estructura es igual para todas, solo cambian los fondos, la insignia y si
// es destacada.
type Card struct {
	// Image es la imagen del banner (la cabecera del detalle y la tarjeta):
	// una ruta en el disco público. Sin imagen se usa Background.
	Image      *string    `json:"image"`
	Background Background `json:"background"`
	// Badge "Promo" no va aquí: sale sola de una promoción vigente.
	Badge    *Badge `json:"badge"`
	Featured bool   `json:"featured"`
	// PageImage es la imagen de fondo de la página del detalle; si está,
	// gana sobre PageBackground. Sin ninguno de los dos, el fondo normal.
	PageImage      *string     `json:"page_image"`
	PageBackground *Background `json:"page_background"`
}

// Images son las rutas de las imágenes de la tarjeta que existen.
func (c Card) Images() []string {
	var paths []string
	for _, path := range []*string{c.Image, c.PageImage} {
		if path != nil {
			paths = append(paths, *path)
		}
	}

	return paths
}

// Background es un fondo de la paleta de la marca.
type Background string

const (
	BackgroundRose  Background = "rose"
	BackgroundNude  Background = "nude"
	BackgroundLilac Background = "lilac"
	BackgroundMint  Background = "mint"
	BackgroundGold  Background = "gold"
)

// Badge es una insignia manual de la tarjeta.
type Badge string

const (
	BadgeNew     Badge = "new"
	BadgePopular Badge = "popular"
)

// ServiceExtra es un extra que ofrece el servicio, con su propio precio y
// duración.
type ServiceExtra struct {
	ExtraID ID    `json:"extra_id"`
	Price   int64 `json:"price"`
	// DurationMin son los minutos que suma a la cita.
	DurationMin int  `json:"duration_min"`
	Active      bool `json:"active"`
}

// SectionType es el tipo de un bloque del detalle.
type SectionType string

const (
	// SectionProcess son los pasos que se le hacen al cliente, en orden.
	SectionProcess SectionType = "process"
	// SectionExtras muestra los extras activos del servicio.
	SectionExtras SectionType = "extras"
	// SectionRecommended son otros servicios sugeridos.
	SectionRecommended SectionType = "recommended"
	SectionIncludes    SectionType = "includes"
	SectionAftercare   SectionType = "aftercare"
	// SectionWarnings son contraindicaciones y avisos, resaltados.
	SectionWarnings SectionType = "warnings"
	SectionFAQ      SectionType = "faq"
	// SectionGallery espera la subida de imágenes del catálogo.
	SectionGallery SectionType = "gallery"
	// SectionText es texto libre en párrafos; nunca HTML.
	SectionText SectionType = "text"
)

// Section es un bloque del detalle. Cada tipo usa solo sus campos; en el JSON
// va con "type" y nada más que esos campos (ver MarshalJSON).
type Section struct {
	Type SectionType
	// Title es obligatorio en process, extras y recommended, y opcional en text.
	Title      string
	Steps      []string
	ServiceIDs []ID
	Included   []string
	Excluded   []string
	// Text es el de aftercare y el cuerpo de text.
	Text string
	// LastsDays es cuánto dura el resultado; TouchUpDays, cada cuánto
	// conviene el retoque.
	LastsDays   *int
	TouchUpDays *int
	// Items son los de warnings.
	Items  []string
	FAQ    []FAQItem
	Images []string
}

type FAQItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// sectionJSON es la forma de cada tipo en el JSON. Items es []string en
// warnings y []FAQItem en faq.
type sectionJSON struct {
	Type        SectionType     `json:"type"`
	Title       *string         `json:"title,omitempty"`
	Steps       *[]string       `json:"steps,omitempty"`
	ServiceIDs  *[]ID           `json:"service_ids,omitempty"`
	Included    *[]string       `json:"included,omitempty"`
	Excluded    *[]string       `json:"excluded,omitempty"`
	Text        *string         `json:"text,omitempty"`
	Body        *string         `json:"body,omitempty"`
	LastsDays   **int           `json:"lasts_days,omitempty"`
	TouchUpDays **int           `json:"touch_up_days,omitempty"`
	Items       json.RawMessage `json:"items,omitempty"`
	Images      *[]string       `json:"images,omitempty"`
}

func (s Section) MarshalJSON() ([]byte, error) {
	out := sectionJSON{Type: s.Type}
	list := func(items []string) *[]string {
		if items == nil {
			items = []string{}
		}
		return &items
	}
	switch s.Type {
	case SectionProcess:
		out.Title, out.Steps = &s.Title, list(s.Steps)
	case SectionExtras:
		out.Title = &s.Title
	case SectionRecommended:
		ids := s.ServiceIDs
		if ids == nil {
			ids = []ID{}
		}
		out.Title, out.ServiceIDs = &s.Title, &ids
	case SectionIncludes:
		out.Included, out.Excluded = list(s.Included), list(s.Excluded)
	case SectionAftercare:
		out.Text, out.LastsDays, out.TouchUpDays = &s.Text, &s.LastsDays, &s.TouchUpDays
	case SectionWarnings:
		out.Items, _ = json.Marshal(list(s.Items))
	case SectionFAQ:
		items := s.FAQ
		if items == nil {
			items = []FAQItem{}
		}
		out.Items, _ = json.Marshal(items)
	case SectionGallery:
		out.Images = list(s.Images)
	case SectionText:
		// Sin título va null, como en Rust.
		var title *string
		if s.Title != "" {
			title = &s.Title
		}
		raw, err := json.Marshal(struct {
			Type  SectionType `json:"type"`
			Title *string     `json:"title"`
			Body  string      `json:"body"`
		}{s.Type, title, s.Text})
		return raw, err
	default:
		return nil, fmt.Errorf("section: unknown type %q", s.Type)
	}

	return json.Marshal(out)
}

func (s *Section) UnmarshalJSON(data []byte) error {
	var in sectionJSON
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}

	*s = Section{Type: in.Type}
	if in.Title != nil {
		s.Title = *in.Title
	}
	for _, list := range []struct {
		from *[]string
		to   *[]string
	}{{in.Steps, &s.Steps}, {in.Included, &s.Included}, {in.Excluded, &s.Excluded}, {in.Images, &s.Images}} {
		if list.from != nil {
			*list.to = *list.from
		}
	}
	if in.ServiceIDs != nil {
		s.ServiceIDs = *in.ServiceIDs
	}
	if in.Text != nil {
		s.Text = *in.Text
	}
	if in.Body != nil {
		s.Text = *in.Body
	}
	if in.LastsDays != nil {
		s.LastsDays = *in.LastsDays
	}
	if in.TouchUpDays != nil {
		s.TouchUpDays = *in.TouchUpDays
	}
	if len(in.Items) > 0 && string(in.Items) != "null" {
		var err error
		if s.Type == SectionFAQ {
			err = json.Unmarshal(in.Items, &s.FAQ)
		} else {
			err = json.Unmarshal(in.Items, &s.Items)
		}
		if err != nil {
			return err
		}
	}

	switch s.Type {
	case SectionProcess, SectionExtras, SectionRecommended, SectionIncludes, SectionAftercare,
		SectionWarnings, SectionFAQ, SectionGallery, SectionText:
		return nil
	}

	return fmt.Errorf("unknown section type %q", s.Type)
}

// ID es el id de otra fila dentro de un JSON. Va como texto, igual que los
// ids de los modelos: así lo leen los clientes en Dart. Acepta también un
// número.
type ID int64

func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(strconv.FormatInt(int64(id), 10))
}

func (id *ID) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		var number int64
		if err := json.Unmarshal(data, &number); err != nil {
			return fmt.Errorf("id: %s is not an id", data)
		}
		*id = ID(number)
		return nil
	}

	number, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return fmt.Errorf("id: %q is not an id", text)
	}
	*id = ID(number)

	return nil
}
