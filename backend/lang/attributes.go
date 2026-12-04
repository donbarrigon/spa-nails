package lang

// Attributes da el nombre en español de cada campo, para mensajes como "El
// campo correo electrónico es obligatorio." La clave es el nombre del campo
// en el JSON (su tag `json`). Un campo anidado puede usar * por cada índice
// de una lista: "extras.*.price". Un campo que no está aquí se muestra con
// su nombre tal cual, o con el que le dé Label en sus reglas.
var Attributes = map[string]string{
	"name":                  "nombre",
	"email":                 "correo electrónico",
	"phone":                 "teléfono",
	"password":              "contraseña",
	"password_confirmation": "confirmación de la contraseña",
	"current_password":      "contraseña actual",
}
