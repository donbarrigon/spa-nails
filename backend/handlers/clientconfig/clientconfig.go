// Package clientconfig es lo que la app y la web necesitan saber del
// servidor para conectarse: el WebSocket, la llave de Web Push y los
// números del spa para llamar o escribir por WhatsApp.
package clientconfig

import (
	"go.laravel.com/web"

	"app/booking"
	"app/services"
)

type Config struct {
	Realtime         services.Realtime `json:"realtime"`
	WebPushPublicKey string            `json:"webpush_public_key"`
	Contact          Contact           `json:"contact"`
	// WhatsApp dice si el usuario puede elegir WhatsApp para los avisos de
	// sus citas y para las promociones: hay plantilla aprobada para cada uno.
	WhatsApp WhatsAppNotices `json:"whatsapp_notices"`
}

type WhatsAppNotices struct {
	Appointments bool `json:"appointments"`
	Promotions   bool `json:"promotions"`
}

type Contact struct {
	Phone    string `json:"phone"`
	WhatsApp string `json:"whatsapp"`
}

func Show(r *web.Request) *web.Response {
	settings, err := booking.LoadSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	s := services.From(r)

	return web.JSON(Config{
		Realtime:         s.Realtime,
		WebPushPublicKey: s.Push.WebPushPublicKey(),
		Contact:          Contact{Phone: settings.ContactPhone, WhatsApp: settings.ContactWhatsApp},
		WhatsApp:         WhatsAppNotices{Appointments: s.WhatsApp.NoticesEnabled(), Promotions: s.WhatsApp.PromotionsEnabled()},
	})
}
