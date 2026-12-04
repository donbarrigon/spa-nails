import '../api_exception.dart';

/// El mensaje para el usuario de un error de la API.
///
/// El backend ya responde en español, así que se muestra su mensaje. Solo se
/// pone uno propio cuando no hay respuesta, cuando falla el servidor (su
/// mensaje no sirve al usuario) o cuando cada campo ya muestra su error.
abstract final class ApiErrors {
  static const network = 'No pudimos conectar con el servidor. Revisa tu conexión e inténtalo de nuevo.';
  static const server = 'Algo falló en el servidor. Inténtalo de nuevo en unos minutos.';
  static const generic = 'No pudimos completar la acción. Inténtalo de nuevo.';
  static const checkFields = 'Revisa los campos marcados.';

  static String of(ApiException e) => switch (e) {
    ApiException(isNetwork: true) => network,
    ApiException(status: >= 500) => server,
    ApiException(status: 422, fields: Map(isNotEmpty: true)) => checkFields,
    ApiException(hasMessage: true) => e.message,
    _ => generic,
  };
}
