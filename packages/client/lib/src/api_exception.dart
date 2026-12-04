/// Error de la API. Laravel responde `{ "message": "..." }` y, en las
/// validaciones (`422`), además `errors` con los mensajes de cada campo:
/// `{ "campo": ["msg", ...] }`. Los campos anidados usan puntos
/// (`extras.0.price`).
final class ApiException implements Exception {
  const ApiException(this.status, this.message, {this.fields = const {}});

  /// No hubo respuesta: sin red, servidor caído, certificado rechazado...
  const ApiException.network(this.message) : status = 0, fields = const {};

  factory ApiException.fromBody(int status, Object? body) {
    if (body is! Map<String, Object?>) return ApiException(status, 'HTTP $status');

    final fields = <String, String>{
      if (body['errors'] case final Map<String, Object?> errors)
        for (final MapEntry(:key, :value) in errors.entries)
          if (value case [final String first, ...]) key: first,
    };
    final message = switch (body['message']) {
      final String m when m.isNotEmpty => m,
      _ => 'HTTP $status',
    };
    return ApiException(status, message, fields: fields);
  }

  /// Código HTTP; `0` si no hubo respuesta.
  final int status;

  /// Mensaje del backend, ya en español (el paquete `lang` del backend traduce
  /// los de Laravel). Sin cuerpo JSON es `HTTP <status>`: ver [hasMessage].
  final String message;

  /// Primer error de cada campo, con los nombres de campo del backend.
  final Map<String, String> fields;

  bool get isNetwork => status == 0;

  /// Si [message] vino del servidor y se puede mostrar.
  bool get hasMessage => !isNetwork && message.isNotEmpty && message != 'HTTP $status';

  @override
  String toString() => 'ApiException($status, $message${fields.isEmpty ? '' : ', $fields'})';
}
