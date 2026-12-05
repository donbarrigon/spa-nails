package lang

// Attributes da el nombre en español de cada campo, para mensajes como "El
// campo correo electrónico es obligatorio." La clave es el nombre del campo
// en el JSON (su tag `json`). Un campo anidado puede usar * por cada índice
// de una lista: "extras.*.price". Un campo que no está aquí se muestra con
// su nombre tal cual, o con el que le dé Label en sus reglas.
var Attributes = map[string]string{
	"nickname":               "nombre de usuario",
	"user":                   "correo o teléfono",
	"code":                   "código",
	"token":                  "enlace",
	"challenge":              "inicio de sesión",
	"method":                 "método de verificación",
	"name":                   "nombre",
	"email":                  "correo electrónico",
	"phone":                  "teléfono",
	"password":               "contraseña",
	"password_confirmation":  "confirmación de la contraseña",
	"current_password":       "contraseña actual",
	"birthdate":              "fecha de nacimiento",
	"document_type":          "tipo de documento",
	"document":               "número de documento",
	"address":                "dirección",
	"city":                   "ciudad",
	"theme":                  "tema",
	"avatar":                 "foto de perfil",
	"banner":                 "imagen de fondo",
	"id_token":               "inicio de sesión con Google",
	"short_description":      "descripción corta",
	"price":                  "precio",
	"duration_min":           "duración",
	"category":               "categoría",
	"background":             "fondo",
	"badge":                  "insignia",
	"description":            "descripción",
	"suggested_price":        "precio sugerido",
	"suggested_duration_min": "duración sugerida",
	"ids":                    "orden",
}
