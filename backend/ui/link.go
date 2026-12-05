package ui

import "context"

// LinkPage es la página de un enlace de la cuenta que se usa con un botón
// (auth.token-link): el JS envía el token a Endpoint con Method.
type LinkPage struct {
	Page
	Intro     string
	Button    string
	DoneTitle string
	DoneText  string
	Endpoint  string
	Method    string
}

func NewLinkPage(ctx context.Context, link LinkPage) LinkPage {
	link.Page = NewPage(ctx, link.Title, SectionNone)

	return link
}
