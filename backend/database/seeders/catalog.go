package seeders

import (
	"context"
	"embed"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

// catalogImages son los banners y fondos del catálogo de ejemplo, generados
// para el seed (formas abstractas, sin personajes ni marcas).
//
//go:embed images/*.jpg
var catalogImages embed.FS

type seedExtra struct {
	name, description string
	price             int64
	minutes           int
}

// Los extras son aditamentos de RPG: cada servicio los ofrece con su precio.
var seedExtras = []seedExtra{
	{"Desgarro", "Cada arañazo deja sangrado durante 3 turnos. Acabado rojo carmesí en la punta.", 15000, 15},
	{"Robo de vida", "Cura al portador un 10 % del daño infligido. Brillo escarlata que late con el pulso.", 25000, 20},
	{"Veneno de basilisco", "Petrifica poco a poco: −1 de agilidad por turno. Esmalte verde tóxico.", 18000, 15},
	{"Golpe crítico", "Filo pulido al diamante: +25 % de probabilidad de crítico.", 20000, 15},
	{"Filo de escarcha", "Ralentiza al objetivo un 30 %. Degradado azul hielo con escarcha.", 16000, 10},
	{"Runas ígneas", "Runas grabadas a mano que arden al contacto: +5 de daño de fuego.", 22000, 25},
	{"Retorno", "Las uñas arrojadas vuelven solas a tu mano. Imán incluido.", 30000, 20},
}

type seedService struct {
	name, short, category string
	price                 int64
	minutes               int
	background            models.Background
	badge                 *models.Badge
	featured              bool
	banner, page          string
	pageBackground        *models.Background
	// extras son los nombres de los que ofrece, al precio sugerido.
	extras      []string
	recommended []string
	sections    func(content *models.ServiceContent)
}

func badge(b models.Badge) *models.Badge                { return &b }
func background(b models.Background) *models.Background { return &b }
func days(n int) *int                                   { return &n }

// standardSections es el cuerpo de casi todos: proceso, extras,
// recomendados, qué incluye, cuidados, advertencias y preguntas.
func standardSections(steps, included, excluded []string, aftercare string, lasts, touchUp int, warnings []string, faq []models.FAQItem) func(*models.ServiceContent) {
	return func(c *models.ServiceContent) {
		c.Sections = []models.Section{
			{Type: models.SectionProcess, Title: "Así forjamos tus uñas", Steps: steps},
			{Type: models.SectionExtras, Title: "Aditamentos disponibles"},
			{Type: models.SectionRecommended, Title: "Completa tu equipo"},
			{Type: models.SectionIncludes, Included: included, Excluded: excluded},
			{Type: models.SectionAftercare, Text: aftercare, LastsDays: days(lasts), TouchUpDays: days(touchUp)},
			{Type: models.SectionWarnings, Items: warnings},
			{Type: models.SectionFAQ, FAQ: faq},
		}
	}
}

var seedServices = []seedService{
	{
		name:     "Uñas arrojadizas de Wolverine",
		short:    "Garras de acero que se lanzan y regresan. Para quien resuelve todo a zarpazos.",
		category: "Arrojadizas", price: 120000, minutes: 90,
		background: models.BackgroundGold, badge: badge(models.BadgePopular), featured: true,
		banner: "arrojadizas.jpg", page: "fondo-acero.jpg",
		extras:      []string{"Desgarro", "Golpe crítico", "Retorno", "Robo de vida"},
		recommended: []string{"Shurikens de francotirador", "Garras de asesino sigiloso"},
		sections: standardSections(
			[]string{"Limado en punta de garra", "Capa base de adamantio (gel endurecido)", "Afilado al diamante", "Balanceo para el lanzamiento", "Sellado con brillo metálico"},
			[]string{"Diez garras de acero", "Afilado y balanceo", "Prueba de lanzamiento en el local"},
			[]string{"Licencia de portador de armas", "Regeneración del cliente"},
			"No lances las uñas el primer día: el gel termina de curar en 24 horas. Recógelas siempre después de cada combate.",
			21, 15,
			[]string{"No apto para quien se muerde las uñas: se corta.", "Prohibido en aeropuertos y juzgados.", "No las lances contra el personal del spa."},
			[]models.FAQItem{
				{Question: "¿De verdad vuelven?", Answer: "Solo con el aditamento Retorno. Sin él, toca ir a buscarlas."},
				{Question: "¿Sirven para abrir latas?", Answer: "Sí, pero gastan el filo: pide un retoque cada 15 días."},
			},
		),
	},
	{
		name:     "Garras de asesino sigiloso",
		short:    "Uñas largas en negro mate que no reflejan la luz. Nadie te ve venir.",
		category: "Garras", price: 85000, minutes: 75,
		background: models.BackgroundLilac, badge: badge(models.BadgeNew),
		banner:      "asesino.jpg",
		extras:      []string{"Veneno de basilisco", "Desgarro", "Robo de vida"},
		recommended: []string{"Manicure de daga envenenada", "Uñas arrojadizas de Wolverine"},
		sections: standardSections(
			[]string{"Retiro silencioso del esmalte anterior", "Extensión en forma de garra", "Esmalte negro mate antirreflejo", "Sellado sin brillo"},
			[]string{"Extensión de garras", "Esmalte mate", "Capucha de cortesía"},
			[]string{"Contratos de asesinato"},
			"Evita el brillo: nada de top coat brillante. Guarda las garras en la sombra cuando no estés en misión.",
			18, 14,
			[]string{"Sigilo reducido si agregas Runas ígneas: brillan."},
			[]models.FAQItem{{Question: "¿Hacen ruido al teclear?", Answer: "No. El acabado mate amortigua el sonido."}},
		),
	},
	{
		name:     "Manicure de daga envenenada",
		short:    "Una punta afilada con veneno verde. Elegante en la cena, letal en la mazmorra.",
		category: "Garras", price: 65000, minutes: 60,
		background: models.BackgroundMint, pageBackground: background(models.BackgroundMint),
		banner:      "daga.jpg",
		extras:      []string{"Veneno de basilisco", "Filo de escarcha", "Golpe crítico"},
		recommended: []string{"Garras de asesino sigiloso"},
		sections: standardSections(
			[]string{"Limado en punta de daga", "Base transparente", "Gotas de veneno en gel verde", "Sellado"},
			[]string{"Manicure completa", "Diseño de gotas de veneno"},
			[]string{"Antídoto"},
			"No te toques los ojos durante las primeras 2 horas. Lava las manos antes de comer, por si acaso.",
			14, 14,
			[]string{"El veneno es decorativo. Casi siempre."},
			[]models.FAQItem{{Question: "¿El veneno es real?", Answer: "Es esmalte verde. El daño de veneno lo pone el aditamento."}},
		),
	},
	{
		name:     "Shurikens de francotirador",
		short:    "Uñas en forma de estrella, aerodinámicas, con acabado azul acero.",
		category: "Arrojadizas", price: 95000, minutes: 80,
		background:  models.BackgroundLilac,
		banner:      "shurikens.jpg",
		extras:      []string{"Retorno", "Golpe crítico", "Runas ígneas"},
		recommended: []string{"Uñas arrojadizas de Wolverine"},
		sections: func(c *models.ServiceContent) {
			c.Sections = []models.Section{
				{Type: models.SectionProcess, Title: "Así las afilamos", Steps: []string{"Corte en estrella de cuatro puntas", "Esmalte azul acero", "Equilibrado para el vuelo"}},
				{Type: models.SectionExtras, Title: "Aditamentos disponibles"},
				{Type: models.SectionText, Title: "Consejo del maestro", Text: "Lanza con la muñeca, **no con el hombro**. Y apunta siempre lejos de la manicurista.\n\n- Distancia ideal: 10 metros\n- Viento en contra: *resta precisión*"},
				{Type: models.SectionRecommended, Title: "Completa tu equipo"},
			}
		},
	},
	{
		name:     "Pedicure del berserker",
		short:    "Pies curtidos para la batalla, con runas de furia en cada uña.",
		category: "Pies de combate", price: 70000, minutes: 70,
		background:  models.BackgroundRose,
		banner:      "berserker.jpg",
		extras:      []string{"Runas ígneas", "Desgarro"},
		recommended: []string{"Uñas de nigromante"},
		sections: standardSections(
			[]string{"Baño de pies en agua hirviendo (tibia, tranquilo)", "Exfoliación con arena de batalla", "Runas de furia a mano", "Sellado resistente a patadas"},
			[]string{"Pedicure completa", "Runas pintadas a mano"},
			[]string{"Control de la ira"},
			"Evita las botas de hierro los primeros 2 días. Hidrata los talones después de cada combate.",
			28, 21,
			[]string{"Si entras en furia durante la sesión, la manicurista se retira."},
			[]models.FAQItem{{Question: "¿Sirven para correr descalzo?", Answer: "Sí, y para patear puertas de mazmorra."}},
		),
	},
	{
		name:     "Uñas de nigromante",
		short:    "Runas verdes que brillan en la oscuridad y un aura de bruma violeta.",
		category: "Garras", price: 110000, minutes: 100,
		background: models.BackgroundMint, badge: badge(models.BadgePopular), featured: true,
		banner: "nigromante.jpg", page: "fondo-runas.jpg",
		extras:      []string{"Robo de vida", "Filo de escarcha", "Runas ígneas"},
		recommended: []string{"Pedicure del berserker", "Manicure de daga envenenada"},
		sections: standardSections(
			[]string{"Ritual de limpieza de cutícula", "Base de esmalte negro", "Círculo de runas fosforescentes", "Invocación del brillo (lámpara UV)"},
			[]string{"Runas que brillan en la oscuridad", "Lámpara UV de cortesía"},
			[]string{"Esbirros no muertos"},
			"Carga las runas con luz 10 minutos al día para que brillen de noche. No las acerques a ajo ni agua bendita.",
			21, 21,
			[]string{"Puede atraer murciélagos.", "No apto para paladines."},
			[]models.FAQItem{{Question: "¿Brillan de verdad?", Answer: "Sí: el esmalte es fosforescente y dura unas 4 horas tras cargarlo."}},
		),
	},
}

// catalog crea el catálogo de ejemplo (uñas de RPG) ya publicado, con sus
// extras e imágenes. Si ya existe un extra del seed no hace nada.
func catalog(ctx context.Context) error {
	exists, err := model.Query[models.Extra]().WhereEq("name", seedExtras[0].name).Exists(ctx)
	if err != nil || exists {
		return err
	}

	extras := map[string]models.Extra{}
	for _, e := range seedExtras {
		extra := models.Extra{
			Name: e.name, Description: e.description, Category: "Aditamentos",
			SuggestedPrice: e.price, SuggestedDurationMin: e.minutes, Active: true,
		}
		if err := model.Create(ctx, &extra); err != nil {
			return err
		}
		extras[e.name] = extra
	}

	last, err := model.Query[models.Service]().Max[*int](ctx, "position")
	if err != nil {
		return err
	}
	position := 0
	if last != nil {
		position = *last + 1
	}

	// Primero se crean todos; los recomendados necesitan los IDs.
	services := map[string]*models.Service{}
	contents := map[string]models.ServiceContent{}
	for i, s := range seedServices {
		content, err := s.content(ctx, extras)
		if err != nil {
			return err
		}
		service := models.Service{Draft: db.NewJSON(content), Position: position + i}
		if err := model.Create(ctx, &service); err != nil {
			return err
		}
		services[s.name], contents[s.name] = &service, content
	}

	now := date.Now(ctx)
	for _, s := range seedServices {
		content := contents[s.name]
		for i := range content.Sections {
			if content.Sections[i].Type != models.SectionRecommended {
				continue
			}
			for _, name := range s.recommended {
				content.Sections[i].ServiceIDs = append(content.Sections[i].ServiceIDs, models.ID(services[name].ID))
			}
		}
		published := db.NewJSON(content)
		err := model.Update(ctx, services[s.name], db.Values{
			"draft": db.NewJSON(content), "published": &published, "published_at": now,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// content arma el contenido y copia sus imágenes al disco público.
func (s seedService) content(ctx context.Context, extras map[string]models.Extra) (models.ServiceContent, error) {
	content := models.ServiceContent{
		Name: s.name, ShortDescription: s.short, Price: s.price, DurationMin: s.minutes, Category: s.category,
		Card: models.Card{
			Background: s.background, Badge: s.badge, Featured: s.featured, PageBackground: s.pageBackground,
		},
		Extras: []models.ServiceExtra{},
		Active: true,
	}
	for _, name := range s.extras {
		extra := extras[name]
		content.Extras = append(content.Extras, models.ServiceExtra{
			ExtraID: models.ID(extra.ID), Price: extra.SuggestedPrice, DurationMin: extra.SuggestedDurationMin, Active: true,
		})
	}
	s.sections(&content)

	var err error
	if content.Card.Image, err = putImage(ctx, s.banner); err != nil {
		return content, err
	}
	if content.Card.PageImage, err = putImage(ctx, s.page); err != nil {
		return content, err
	}

	return content, nil
}

// putImage copia una imagen del seed a services/ en el disco público; nil si
// name está vacío.
func putImage(ctx context.Context, name string) (*string, error) {
	if name == "" {
		return nil, nil
	}
	bytes, err := catalogImages.ReadFile("images/" + name)
	if err != nil {
		return nil, err
	}
	path := "services/seed-" + name
	if err := storage.Use("public").Put(ctx, path, bytes); err != nil {
		return nil, err
	}

	return &path, nil
}
