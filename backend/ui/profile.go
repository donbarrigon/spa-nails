package ui

import "context"

// Tab es una pantalla del perfil (ProfileTab en mobile).
type Tab struct {
	Title string
	// Short es para la barra de abajo, donde no cabe el título completo.
	Short string
	Icon  string
	Href  string
}

var (
	TabOverview    = Tab{Title: "Mi perfil", Short: "Perfil", Icon: "person", Href: "/profile"}
	TabAccount     = Tab{Title: "Autenticación", Short: "Acceso", Icon: "lock", Href: "/profile/account"}
	TabPersonal    = Tab{Title: "Datos personales", Short: "Datos", Icon: "badge", Href: "/profile/personal"}
	TabPreferences = Tab{Title: "Preferencias", Short: "Preferencias", Icon: "tune", Href: "/profile/preferences"}

	Tabs = []Tab{TabOverview, TabAccount, TabPersonal, TabPreferences}
)

// ProfilePage es una pantalla del perfil. Siempre tiene usuario: las rutas
// del perfil piden sesión.
type ProfilePage struct {
	Page
	Tab           Tab
	Tabs          []Tab
	DocumentTypes []Option
}

func NewProfilePage(ctx context.Context, tab Tab) ProfilePage {
	return ProfilePage{
		Page:          NewPage(ctx, tab.Title, SectionProfile),
		Tab:           tab,
		Tabs:          Tabs,
		DocumentTypes: DocumentTypes,
	}
}
