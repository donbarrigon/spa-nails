// Package catalog es lo que comparten el catálogo público y el dashboard:
// qué servicios ve el cliente, el detalle de un servicio y las plantillas de
// secciones para crear uno.
package catalog

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

const (
	// MaxPrice es el precio máximo de un servicio o extra, en pesos.
	MaxPrice = 10_000_000
	// MaxDuration es la duración máxima de un servicio o extra, en minutos.
	MaxDuration = 480
)

// Services son los servicios no borrados, en el orden del catálogo.
func Services() *model.Builder[models.Service] {
	return model.Query[models.Service]().OrderBy("position")
}

// Published son los servicios que ve el cliente: publicados y activos.
func Published() *model.Builder[models.Service] {
	return Services().WhereNotNull("published").WhereRaw("(published->>'active')::boolean")
}

// Search filtra Published por el texto de la barra de búsqueda (en nombre,
// descripción, categoría y los extras activos que ofrece, sin distinguir
// mayúsculas) y por el chip de categoría. Los dos pueden ir vacíos.
func Search(q, category string) *model.Builder[models.Service] {
	query := Published()
	if q = Squish(q); q != "" {
		pattern := "%" + escapeLike(string([]rune(q)[:min(len([]rune(q)), 60)])) + "%"
		query = query.WhereGroup(func(group *model.Builder[models.Service]) *model.Builder[models.Service] {
			return group.WhereRaw("published->>'name' ilike ?", pattern).
				OrWhereRaw("published->>'short_description' ilike ?", pattern).
				OrWhereRaw("published->>'category' ilike ?", pattern).
				OrWhereRaw("exists (select 1 from jsonb_array_elements(published->'extras') offered "+
					"join extras on extras.id = (offered->>'extra_id')::bigint "+
					"where (offered->>'active')::boolean and extras.active and extras.name ilike ?)", pattern)
		})
	}
	if category = Squish(category); category != "" {
		query = query.WhereRaw("published->>'category' = ?", category)
	}

	return query
}

// Categories son las categorías de lo publicado, sin repetir y en orden.
func Categories(ctx context.Context) ([]string, error) {
	services, err := Published().Get(ctx)
	if err != nil {
		return nil, err
	}

	var categories []string
	for _, service := range services {
		categories = append(categories, service.Published.V.Category)
	}
	slices.Sort(categories)

	return slices.Compact(categories), nil
}

// Related son los extras de content que siguen activos y sus servicios
// recomendados que siguen publicados.
func Related(ctx context.Context, content models.ServiceContent) ([]models.Extra, []models.Service, error) {
	var extraIDs, recommendedIDs []models.ID
	for _, extra := range content.Extras {
		extraIDs = append(extraIDs, extra.ExtraID)
	}
	for _, section := range content.Sections {
		if section.Type == models.SectionRecommended {
			recommendedIDs = append(recommendedIDs, section.ServiceIDs...)
		}
	}

	var extras []models.Extra
	var recommended []models.Service
	var err error
	if len(extraIDs) > 0 {
		extras, err = model.Query[models.Extra]().WhereEq("active", true).WhereIn("id", extraIDs).Get(ctx)
		if err != nil {
			return nil, nil, err
		}
	}
	if len(recommendedIDs) > 0 {
		recommended, err = Published().WhereIn("id", recommendedIDs).Get(ctx)
		if err != nil {
			return nil, nil, err
		}
	}

	return extras, recommended, nil
}

// Squish quita los espacios de las puntas y deja uno solo entre palabras.
func Squish(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// escapeLike hace que %, _ y \ del texto se busquen tal cual.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
