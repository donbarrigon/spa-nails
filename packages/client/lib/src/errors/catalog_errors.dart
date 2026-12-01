import '../api_exception.dart';
import 'auth_errors.dart';

/// Pasa los errores de las rutas del catálogo (`/api/admin/catalog/...`) a
/// español. Los errores de campo llegan en inglés con la ruta del campo
/// (`name`, `extras.0.price`, `sections.2.steps`); se traducen por patrón.
abstract final class CatalogErrors {
  /// Mensaje general para el formulario.
  static String of(ApiException e) => switch ((e.status, e.message)) {
        (401, _) => 'Tu sesión venció. Vuelve a iniciar sesión.',
        (403, _) => 'No tienes permiso para hacer esto.',
        (404, _) => 'Ya no existe. Recarga la página.',
        (422, 'Some extras do not exist') => 'Algún extra marcado ya no existe. Recarga la página.',
        (422, 'Some recommended services do not exist') =>
          'Algún servicio recomendado ya no existe. Recarga la página.',
        (422, 'A service cannot recommend itself') => 'Un servicio no puede recomendarse a sí mismo.',
        (422, 'Send every service exactly once') => 'El catálogo cambió mientras ordenabas. Recarga la página.',
        _ => AuthErrors.of(e),
      };

  /// Errores por campo, con el mismo nombre de campo y el mensaje en español.
  static Map<String, String> fields(ApiException e) => {
        for (final MapEntry(:key, :value) in e.fields.entries) key: field(value),
      };

  /// Un mensaje de campo del backend en español.
  static String field(String message) {
    for (final (pattern, spanish) in _exact) {
      if (message.contains(pattern)) return spanish;
    }
    if (_between.firstMatch(message) case final m?) return 'Debe estar entre ${m[1]} y ${m[2]}.';
    if (_maxChars.firstMatch(message) case final m?) return 'Es obligatorio y puede tener hasta ${m[1]} caracteres.';
    if (_atLeast.firstMatch(message) case final m?) return 'Debe tener al menos ${m[1]}.';
    if (_atMost.firstMatch(message) case final m?) return 'Puede tener hasta ${m[1]}.';
    if (message.contains('is required')) return 'Es obligatorio.';
    return message;
  }

  static final _between = RegExp(r'must be between (\d+) and (\d+)$');
  static final _maxChars = RegExp(r'is required and must be at most (\d+) characters');
  static final _atLeast = RegExp(r'must be at least (\d+)');
  static final _atMost = RegExp(r'must be at most (\d+)');

  static const _exact = [
    ('has too many items', 'Tiene demasiados elementos.'),
    ('is repeated', 'Está repetido.'),
    ('must be a valid price', 'El precio no es válido.'),
    ('is too long', 'La duración es demasiado larga.'),
    ('add at least one extra or remove the extras section',
        'Marca al menos un extra o quita la sección de extras.'),
    ('must have between 1 and 20 items', 'Agrega entre 1 y 20 líneas.'),
    ('each item must have between 1 and 200 characters', 'Cada línea puede tener hasta 200 caracteres.'),
    ('choose between 1 and 6 different services', 'Elige entre 1 y 6 servicios.'),
    ('add between 1 and 20 items to at least one list', 'Agrega entre 1 y 20 líneas en al menos una de las listas.'),
    ('each question needs', 'Cada pregunta necesita su respuesta. Pregunta: hasta 150 caracteres; respuesta: hasta 1000.'),
    ('the gallery is not available yet', 'La galería todavía no está disponible.'),
    ('must not repeat services', 'Hay servicios repetidos.'),
  ];
}
