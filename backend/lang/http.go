package lang

// messages pasa a español los mensajes fijos que Laravel for Go pone en sus
// respuestas de error: los de autenticación, autorización, firmas y límites,
// y la frase de cada estado HTTP ("Not Found", "Page Expired"...). Se
// incluyen los nombres viejos de net/http y los de RFC 9110 que usa Laravel.
var messages = map[string]string{
	"Unauthenticated.":             "No has iniciado sesión.",
	"This action is unauthorized.": "No tienes permiso para realizar esta acción.",
	"Invalid signature.":           "El enlace no es válido o ya venció.",
	"Too Many Attempts.":           "Hiciste demasiados intentos. Espera un momento y vuelve a intentarlo.",
	"The given data was invalid.":  "Los datos enviados no son válidos.",

	"Bad Request":                     "Solicitud incorrecta",
	"Unauthorized":                    "No autorizado",
	"Payment Required":                "Pago requerido",
	"Forbidden":                       "Prohibido",
	"Not Found":                       "No encontrado",
	"Method Not Allowed":              "Método no permitido",
	"Not Acceptable":                  "No aceptable",
	"Request Timeout":                 "La solicitud tardó demasiado",
	"Conflict":                        "Conflicto",
	"Gone":                            "Ya no está disponible",
	"Length Required":                 "Falta la longitud del contenido",
	"Precondition Failed":             "Falló una condición previa",
	"Content Too Large":               "El contenido es demasiado grande",
	"Request Entity Too Large":        "El contenido es demasiado grande",
	"URI Too Long":                    "La dirección es demasiado larga",
	"Request URI Too Long":            "La dirección es demasiado larga",
	"Unsupported Media Type":          "Tipo de contenido no admitido",
	"Page Expired":                    "La página expiró. Recárgala y vuelve a intentarlo",
	"Unprocessable Content":           "Los datos no se pueden procesar",
	"Unprocessable Entity":            "Los datos no se pueden procesar",
	"Locked":                          "Bloqueado",
	"Too Many Requests":               "Demasiadas solicitudes",
	"Request Header Fields Too Large": "Los encabezados son demasiado grandes",
	"Server Error":                    "Error del servidor",
	"Internal Server Error":           "Error del servidor",
	"Not Implemented":                 "No implementado",
	"Bad Gateway":                     "Error de la puerta de enlace",
	"Service Unavailable":             "Servicio no disponible",
	"Gateway Timeout":                 "La puerta de enlace tardó demasiado",
}
