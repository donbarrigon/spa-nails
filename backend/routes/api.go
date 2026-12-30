package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/appointments"
	"app/handlers/appointments/cancellations"
	"app/handlers/appointments/prepayments"
	"app/handlers/appointments/reschedules"
	"app/handlers/appointments/rescheduleslots"
	"app/handlers/auth/alldevices"
	"app/handlers/auth/authenticators"
	"app/handlers/auth/availability"
	"app/handlers/auth/challenges"
	"app/handlers/auth/closedaccounts"
	"app/handlers/auth/devices"
	"app/handlers/auth/emailchanges"
	"app/handlers/auth/emailreversals"
	"app/handlers/auth/emailverifications"
	"app/handlers/auth/googleaccounts"
	"app/handlers/auth/googleregistrations"
	"app/handlers/auth/googlesessions"
	"app/handlers/auth/passwordresets"
	"app/handlers/auth/passwords"
	"app/handlers/auth/phonechanges"
	"app/handlers/auth/phonepasswordresets"
	"app/handlers/auth/phonereversals"
	"app/handlers/auth/phoneverifications"
	"app/handlers/auth/registrations"
	"app/handlers/auth/sessions"
	"app/handlers/auth/twofactor"
	"app/handlers/auth/whatsappcodes"
	"app/handlers/auth/whatsappsessions"
	"app/handlers/billing/accounts"
	"app/handlers/billing/balance"
	"app/handlers/billing/balancepayments"
	"app/handlers/billing/checkouts"
	"app/handlers/billing/discountcodes"
	"app/handlers/billing/paymentreceipts"
	bookingavailability "app/handlers/booking/availability"
	"app/handlers/booking/manicurists"
	"app/handlers/catalog/services"
	"app/handlers/chat/attachments"
	"app/handlers/chat/contacts"
	"app/handlers/chat/conversations"
	"app/handlers/chat/members"
	"app/handlers/chat/messages"
	"app/handlers/chat/readmarkers"
	"app/handlers/clientconfig"
	"app/handlers/dashboard/accountlinereturns"
	"app/handlers/dashboard/accountlines"
	"app/handlers/dashboard/accountpayments"
	"app/handlers/dashboard/accountproducts"
	dashboardaccounts "app/handlers/dashboard/accounts"
	"app/handlers/dashboard/accountstock"
	"app/handlers/dashboard/accountvoids"
	"app/handlers/dashboard/appointmentaccounts"
	"app/handlers/dashboard/appointmentcancellations"
	"app/handlers/dashboard/appointmentrequests"
	dashboardappointments "app/handlers/dashboard/appointments"
	"app/handlers/dashboard/bannerimages"
	"app/handlers/dashboard/bookingsettings"
	"app/handlers/dashboard/closures"
	"app/handlers/dashboard/containercompletions"
	"app/handlers/dashboard/containers"
	"app/handlers/dashboard/customerbalances"
	"app/handlers/dashboard/customerrefunds"
	"app/handlers/dashboard/customers"
	dashboarddiscountcodes "app/handlers/dashboard/discountcodes"
	"app/handlers/dashboard/extras"
	"app/handlers/dashboard/internalorderdecisions"
	"app/handlers/dashboard/internalorderdeliveries"
	"app/handlers/dashboard/internalorderreturns"
	"app/handlers/dashboard/internalorders"
	"app/handlers/dashboard/itemassignments"
	"app/handlers/dashboard/itemclosures"
	"app/handlers/dashboard/itemstatuses"
	"app/handlers/dashboard/pageimages"
	"app/handlers/dashboard/previews"
	"app/handlers/dashboard/productimages"
	"app/handlers/dashboard/productpublications"
	"app/handlers/dashboard/products"
	"app/handlers/dashboard/promotionimages"
	"app/handlers/dashboard/promotionpublications"
	dashboardpromotions "app/handlers/dashboard/promotions"
	"app/handlers/dashboard/publications"
	"app/handlers/dashboard/purchaseclosures"
	"app/handlers/dashboard/purchasefiles"
	"app/handlers/dashboard/purchaseholders"
	"app/handlers/dashboard/purchaselines"
	"app/handlers/dashboard/purchaseorderclosures"
	"app/handlers/dashboard/purchaseorders"
	"app/handlers/dashboard/purchases"
	"app/handlers/dashboard/restorations"
	"app/handlers/dashboard/saleproducts"
	"app/handlers/dashboard/serviceorder"
	dashboardservices "app/handlers/dashboard/services"
	"app/handlers/dashboard/staff"
	"app/handlers/dashboard/staffavailability"
	"app/handlers/dashboard/stockminimums"
	"app/handlers/dashboard/stockmovements"
	"app/handlers/dashboard/suppliers"
	"app/handlers/dashboard/supplies"
	"app/handlers/dashboard/templates"
	"app/handlers/dashboard/timeoffs"
	"app/handlers/dashboard/trash"
	"app/handlers/notifications/notificationreads"
	"app/handlers/notifications/notifications"
	"app/handlers/notifications/pushsubscriptions"
	"app/handlers/profile/avatars"
	"app/handlers/profile/banners"
	"app/handlers/profile/notificationsettings"
	"app/handlers/profile/preferences"
	"app/handlers/profile/profiles"
	"app/handlers/promotions/promotions"
	"app/handlers/promotions/promotionviews"
	wompiwebhook "app/handlers/webhooks/wompi"
)

// API es la API JSON de la web y de la app (/api/...). Usa la sesión por
// cookie y la protección CSRF, como las páginas (ver bootstrap/app.go): el
// navegador pasa la protección por ser del mismo sitio, y la app con el
// header X-XSRF-TOKEN.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	// La app pide aquí su primera cookie XSRF-TOKEN, antes de enviar nada.
	route.Get("/csrf-cookie", csrfCookie).Name("csrf-cookie")
	route.Singleton("client-config", routing.Singleton{Show: clientconfig.Show})

	route.Prefix("/catalog").Name("catalog.").
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("catalog")).
		Resource("services", routing.Resource{Index: services.Index, Show: services.Show})
	route.Prefix("/booking").Name("booking.").
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("booking")).
		Group(func(route *routing.Router) {
			route.Resource("manicurists", routing.Resource{Index: manicurists.Index})
			route.Singleton("availability", routing.Singleton{Store: bookingavailability.Store})
		})
	route.Name("api.").Middleware(middleware.ThrottlePerMinute(30).WithBucket("appointments"), auth.Authenticate{}).
		Group(func(route *routing.Router) {
			route.Resource("appointments", routing.Resource{Index: appointments.Index, Store: appointments.Store, Show: appointments.Show})
			route.Prefix("/appointments/{appointment}").Name("appointments.").Group(func(route *routing.Router) {
				route.Singleton("cancellation", routing.Singleton{Store: cancellations.Store})
				route.Singleton("reschedule", routing.Singleton{Store: reschedules.Store})
				route.Singleton("reschedule-slots", routing.Singleton{Store: rescheduleslots.Store})
				route.Singleton("account", routing.Singleton{Store: prepayments.Store})
			})
			route.Resource("accounts", routing.Resource{Index: accounts.Index, Show: accounts.Show})
			route.Prefix("/accounts/{account}").Name("accounts.").Group(func(route *routing.Router) {
				route.Singleton("discount-code", routing.Singleton{Store: discountcodes.Store, Destroy: discountcodes.Destroy})
				route.Singleton("balance-payment", routing.Singleton{Store: balancepayments.Store})
				route.Singleton("checkout", routing.Singleton{Store: checkouts.Store})
				route.Prefix("/payments/{payment}").Name("payments.").
					Singleton("receipt", routing.Singleton{Show: paymentreceipts.Show})
			})
			route.Singleton("balance", routing.Singleton{Show: balance.Show})
			route.Prefix("/promotions/{promotion}").Name("promotions.").
				Singleton("view", routing.Singleton{Store: promotionviews.Store})
		})
	route.Middleware(middleware.ThrottlePerMinute(60).WithBucket("promotions")).
		Resource("promotions", routing.Resource{Index: promotions.Index})
	// Wompi no tiene sesión ni token CSRF: el evento va firmado.
	route.Post("/webhooks/wompi", wompiwebhook.Store).Name("webhooks.wompi").
		Without(middleware.ValidateCSRFToken{})
	route.Name("api.").Middleware(middleware.ThrottlePerMinute(120).WithBucket("chat"), auth.Authenticate{}).Group(inbox)
	route.Prefix("/admin").Name("admin.").
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("admin"), auth.Authenticate{}).
		Group(admin)

	users := route.Prefix("/users").Name("users.").Middleware(middleware.ThrottlePerMinute(30).WithBucket("users"))
	users.Prefix("/auth").Name("auth.").Group(account)
	users.Middleware(auth.Authenticate{}).Group(profile)
}

// account son la cuenta y la sesión: /api/users/auth/...
func account(route *routing.Router) {
	route.Singleton("registration", routing.Singleton{Store: registrations.Store})
	route.Singleton("availability", routing.Singleton{Store: availability.Store})

	route.Singleton("session", routing.Singleton{Store: sessions.Store, Destroy: sessions.Destroy})
	route.Singleton("two-factor-challenge", routing.Singleton{Store: challenges.Store, Update: challenges.Update})
	route.Singleton("whatsapp-code", routing.Singleton{Store: whatsappcodes.Store})
	route.Singleton("whatsapp-session", routing.Singleton{Store: whatsappsessions.Store})
	route.Singleton("google-session", routing.Singleton{Store: googlesessions.Store})
	route.Singleton("google-registration", routing.Singleton{Store: googleregistrations.Store})

	route.Singleton("password-reset", routing.Singleton{Store: passwordresets.Store, Update: passwordresets.Update})
	route.Singleton("phone-password-reset", routing.Singleton{Update: phonepasswordresets.Update})
	route.Singleton("email-verification", routing.Singleton{Update: emailverifications.Update})
	route.Singleton("email-change", routing.Singleton{Update: emailchanges.Update})
	route.Singleton("email-reversal", routing.Singleton{Store: emailreversals.Store})
	route.Singleton("phone-reversal", routing.Singleton{Store: phonereversals.Store})

	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Singleton("session", routing.Singleton{Show: sessions.Show})
	signedIn.Singleton("password", routing.Singleton{Update: passwords.Update})
	signedIn.Singleton("two-factor", routing.Singleton{Update: twofactor.Update, Destroy: twofactor.Destroy})
	signedIn.Singleton("totp", routing.Singleton{Store: authenticators.Store, Update: authenticators.Update})
	signedIn.Singleton("google-account", routing.Singleton{Store: googleaccounts.Store, Destroy: googleaccounts.Destroy})
	signedIn.Singleton("email-verification", routing.Singleton{Store: emailverifications.Store})
	signedIn.Singleton("phone-verification", routing.Singleton{Store: phoneverifications.Store, Update: phoneverifications.Update})
	signedIn.Singleton("email-change", routing.Singleton{Store: emailchanges.Store, Destroy: emailchanges.Destroy})
	signedIn.Singleton("phone-change", routing.Singleton{Store: phonechanges.Store, Update: phonechanges.Update, Destroy: phonechanges.Destroy})
	signedIn.Resource("devices", routing.Resource{Index: devices.Index, Destroy: devices.Destroy})
	signedIn.Delete("/devices", alldevices.Destroy).Name("devices.destroy-all")
	signedIn.Singleton("account", routing.Singleton{Destroy: closedaccounts.Destroy})
}

// inbox son los mensajes y los avisos: /api/conversations, /api/notifications...
func inbox(route *routing.Router) {
	route.Resource("conversations", routing.Resource{
		Index:  conversations.Index,
		Store:  conversations.Store,
		Show:   conversations.Show,
		Update: conversations.Update,
	})
	route.Prefix("/conversations/{conversation}").Name("conversations.").Group(func(route *routing.Router) {
		route.Resource("messages", routing.Resource{Index: messages.Index, Store: messages.Store})
		route.Resource("members", routing.Resource{Store: members.Store, Destroy: members.Destroy})
		route.Singleton("read", routing.Singleton{Update: readmarkers.Update})
	})
	route.Prefix("/messages/{message}").Name("messages.").
		Singleton("attachment", routing.Singleton{Show: attachments.Show})
	route.Resource("contacts", routing.Resource{Index: contacts.Index})

	route.Resource("notifications", routing.Resource{Index: notifications.Index})
	route.Put("/notifications/read", notificationreads.UpdateAll).Name("notifications.read-all")
	route.Prefix("/notifications/{notification}").Name("notifications.").
		Singleton("read", routing.Singleton{Update: notificationreads.Update})
	route.Singleton("push-subscription", routing.Singleton{
		Store: pushsubscriptions.Store, Destroy: pushsubscriptions.Destroy,
	})
}

// profile son los datos del perfil: /api/users/profile/...
func profile(route *routing.Router) {
	route.Singleton("profile", routing.Singleton{Update: profiles.Update})
	profile := route.Prefix("/profile").Name("profile.")
	profile.Singleton("preferences", routing.Singleton{Update: preferences.Update})
	profile.Singleton("notifications", routing.Singleton{Update: notificationsettings.Update})
	profile.Singleton("avatar", routing.Singleton{Update: avatars.Update, Destroy: avatars.Destroy})
	profile.Singleton("banner", routing.Singleton{Update: banners.Update, Destroy: banners.Destroy})
}

// admin es el dashboard de la app: /api/admin/... Cada handler revisa su
// policy.
func admin(route *routing.Router) {
	route.Prefix("/catalog").Name("catalog.").Group(func(route *routing.Router) {
		route.Resource("templates", routing.Resource{Index: templates.Index})
		route.Singleton("service-order", routing.Singleton{Update: serviceorder.Update})
		route.Resource("services", routing.Resource{
			Index:   dashboardservices.Index,
			Store:   dashboardservices.Store,
			Show:    dashboardservices.Show,
			Update:  dashboardservices.Update,
			Destroy: dashboardservices.Destroy,
		})
		route.Prefix("/services/{service}").Name("services.").Group(func(route *routing.Router) {
			route.Singleton("publication", routing.Singleton{Store: publications.Store, Destroy: publications.Destroy})
			route.Singleton("preview", routing.Singleton{Show: previews.Show})
			route.Singleton("banner-image", routing.Singleton{Update: bannerimages.Update, Destroy: bannerimages.Destroy})
			route.Singleton("page-image", routing.Singleton{Update: pageimages.Update, Destroy: pageimages.Destroy})
		})
		route.Resource("extras", routing.Resource{
			Index:   extras.Index,
			Store:   extras.Store,
			Show:    extras.Show,
			Update:  extras.Update,
			Destroy: extras.Destroy,
		})
	})
	route.Resource("staff", routing.Resource{
		Index:   staff.Index,
		Store:   staff.Store,
		Update:  staff.Update,
		Destroy: staff.Destroy,
	})
	route.Prefix("/staff/{staff}").Name("staff.").
		Resource("time-offs", routing.Resource{Index: timeoffs.Index, Store: timeoffs.Store})
	route.Resource("time-offs", routing.Resource{Update: timeoffs.Update, Destroy: timeoffs.Destroy})
	route.Resource("closures", routing.Resource{
		Index:   closures.Index,
		Store:   closures.Store,
		Update:  closures.Update,
		Destroy: closures.Destroy,
	})
	route.Singleton("booking-settings", routing.Singleton{Show: bookingsettings.Show, Update: bookingsettings.Update})

	route.Resource("appointments", routing.Resource{
		Index: dashboardappointments.Index,
		Store: dashboardappointments.Store,
		Show:  dashboardappointments.Show,
	})
	route.Prefix("/appointments/{appointment}").Name("appointments.").Group(func(route *routing.Router) {
		route.Singleton("cancellation", routing.Singleton{Store: appointmentcancellations.Store})
		route.Singleton("account", routing.Singleton{Store: appointmentaccounts.Store})
	})
	route.Resource("appointment-requests", routing.Resource{Update: appointmentrequests.Update})
	route.Singleton("availability", routing.Singleton{Store: staffavailability.Store})
	route.Resource("customers", routing.Resource{Index: customers.Index})
	route.Prefix("/appointment-items/{item}").Name("appointment-items.").Group(func(route *routing.Router) {
		route.Singleton("status", routing.Singleton{Update: itemstatuses.Update})
		route.Singleton("assignment", routing.Singleton{Update: itemassignments.Update})
		route.Singleton("closure", routing.Singleton{Update: itemclosures.Update})
	})

	route.Resource("accounts", routing.Resource{
		Index:  dashboardaccounts.Index,
		Store:  dashboardaccounts.Store,
		Show:   dashboardaccounts.Show,
		Update: dashboardaccounts.Update,
	})
	route.Prefix("/accounts/{account}").Name("accounts.").Group(func(route *routing.Router) {
		route.Resource("lines", routing.Resource{Store: accountlines.Store})
		route.Resource("products", routing.Resource{Store: accountproducts.Store})
		route.Resource("payments", routing.Resource{Store: accountpayments.Store})
		route.Prefix("/payments/{payment}").Name("payments.").
			Singleton("receipt", routing.Singleton{Show: paymentreceipts.Show})
		route.Singleton("void", routing.Singleton{Store: accountvoids.Store})
		route.Singleton("stock", routing.Singleton{Store: accountstock.Store})
		route.Singleton("discount-code", routing.Singleton{Store: discountcodes.Store, Destroy: discountcodes.Destroy})
	})
	route.Resource("account-lines", routing.Resource{Update: accountlines.Update, Destroy: accountlines.Destroy})
	route.Prefix("/account-lines/{account_line}").Name("account-lines.").
		Singleton("return", routing.Singleton{Update: accountlinereturns.Update})
	route.Resource("sale-products", routing.Resource{Index: saleproducts.Index})
	route.Prefix("/customers/{customer}").Name("customers.").Group(func(route *routing.Router) {
		route.Singleton("balance", routing.Singleton{Show: customerbalances.Show})
		route.Resource("refunds", routing.Resource{Store: customerrefunds.Store})
	})

	route.Resource("promotions", routing.Resource{
		Index:   dashboardpromotions.Index,
		Store:   dashboardpromotions.Store,
		Update:  dashboardpromotions.Update,
		Destroy: dashboardpromotions.Destroy,
	})
	route.Prefix("/promotions/{promotion}").Name("promotions.").Group(func(route *routing.Router) {
		route.Singleton("publication", routing.Singleton{Store: promotionpublications.Store, Destroy: promotionpublications.Destroy})
		route.Singleton("image", routing.Singleton{Update: promotionimages.Update, Destroy: promotionimages.Destroy})
	})
	route.Resource("discount-codes", routing.Resource{
		Index:   dashboarddiscountcodes.Index,
		Store:   dashboarddiscountcodes.Store,
		Update:  dashboarddiscountcodes.Update,
		Destroy: dashboarddiscountcodes.Destroy,
	})

	route.Resource("products", routing.Resource{
		Index:   products.Index,
		Store:   products.Store,
		Update:  products.Update,
		Destroy: products.Destroy,
	})
	route.Prefix("/products/{product}").Name("products.").Group(func(route *routing.Router) {
		route.Singleton("publication", routing.Singleton{Store: productpublications.Store, Destroy: productpublications.Destroy})
		route.Singleton("images", routing.Singleton{Store: productimages.Store, Update: productimages.Update})
	})

	route.Prefix("/product-variants/{variant}").Name("product-variants.").Group(func(route *routing.Router) {
		route.Resource("movements", routing.Resource{Index: stockmovements.Index, Store: stockmovements.Store})
		route.Singleton("minimums", routing.Singleton{Update: stockminimums.Update})
	})
	route.Resource("suppliers", routing.Resource{
		Index:   suppliers.Index,
		Store:   suppliers.Store,
		Update:  suppliers.Update,
		Destroy: suppliers.Destroy,
	})
	route.Resource("purchase-orders", routing.Resource{
		Index:   purchaseorders.Index,
		Store:   purchaseorders.Store,
		Update:  purchaseorders.Update,
		Destroy: purchaseorders.Destroy,
	})
	route.Prefix("/purchase-orders/{purchase_order}").Name("purchase-orders.").
		Singleton("closure", routing.Singleton{Store: purchaseorderclosures.Store, Destroy: purchaseorderclosures.Destroy})
	route.Resource("purchases", routing.Resource{
		Index:   purchases.Index,
		Store:   purchases.Store,
		Show:    purchases.Show,
		Update:  purchases.Update,
		Destroy: purchases.Destroy,
	})
	route.Prefix("/purchases/{purchase}").Name("purchases.").Group(func(route *routing.Router) {
		route.Resource("lines", routing.Resource{Store: purchaselines.Store})
		route.Singleton("closure", routing.Singleton{Store: purchaseclosures.Store, Destroy: purchaseclosures.Destroy})
		route.Singleton("holder", routing.Singleton{Store: purchaseholders.Store})
		route.Singleton("file", routing.Singleton{Show: purchasefiles.Show, Update: purchasefiles.Update})
	})
	route.Resource("purchase-lines", routing.Resource{Update: purchaselines.Update, Destroy: purchaselines.Destroy})

	route.Singleton("supplies", routing.Singleton{Show: supplies.Show})
	route.Resource("internal-orders", routing.Resource{
		Index:   internalorders.Index,
		Store:   internalorders.Store,
		Destroy: internalorders.Destroy,
	})
	route.Prefix("/internal-orders/{internal_order}").Name("internal-orders.").Group(func(route *routing.Router) {
		route.Singleton("decision", routing.Singleton{Update: internalorderdecisions.Update})
		route.Singleton("delivery", routing.Singleton{Store: internalorderdeliveries.Store})
		route.Resource("returns", routing.Resource{Store: internalorderreturns.Store})
	})
	route.Resource("containers", routing.Resource{
		Index:   containers.Index,
		Store:   containers.Store,
		Destroy: containers.Destroy,
	})
	route.Prefix("/containers/{container}").Name("containers.").
		Singleton("completion", routing.Singleton{Store: containercompletions.Store})

	route.Resource("trash", routing.Resource{Index: trash.Index, Destroy: trash.Destroy})
	route.Prefix("/trash/{trash}").Name("trash.").
		Singleton("restoration", routing.Singleton{Store: restorations.Store})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

// csrfCookie responde vacío: la cookie XSRF-TOKEN la pone ValidateCSRFToken
// en cada respuesta.
func csrfCookie(*web.Request) *web.Response {
	return web.NoContent()
}
