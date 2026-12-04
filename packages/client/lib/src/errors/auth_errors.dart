import 'api_errors.dart';

/// Mensajes de autenticación que arma el cliente, no el backend: los del
/// inicio de sesión con Google y los de la comprobación de datos repetidos
/// mientras se escribe el registro. Los errores de la API van con [ApiErrors].
abstract final class AuthErrors {
  static const google = 'No pudimos iniciar sesión con Google. Inténtalo de nuevo.';
  static const googleAccountExists =
      'Ya tienes una cuenta con este correo. Inicia sesión con tu contraseña y vincula Google desde tu perfil.';
  static const signInExpired = 'Tu inicio de sesión venció. Vuelve a ingresar tus datos.';

  /// Error de cada campo del registro cuando el dato ya es de otra cuenta.
  static const registerTaken = {
    'nickname': 'Este nombre de usuario ya está en uso',
    'email': 'Ya hay una cuenta con este correo',
    'phone': 'Ya hay una cuenta con este teléfono',
  };
}
