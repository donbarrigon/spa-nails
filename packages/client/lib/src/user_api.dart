import 'package:shared/shared.dart';

import 'api_client.dart';
import 'api_exception.dart';

/// Resultado del primer paso del login (contraseña o Google).
sealed class LoginResult {
  const LoginResult();
}

/// La cuenta no tiene segundo factor: la sesión ya está creada.
final class LoggedIn extends LoginResult {
  const LoggedIn(this.user);
  final SessionUser user;
}

/// La cuenta tiene segundo factor: falta enviar el código con [challenge].
final class TwoFactorRequired extends LoginResult {
  const TwoFactorRequired(this.challenge);
  final TwoFactorChallenge challenge;
}

/// Rutas `/api/users/auth/...` de la cuenta y la sesión. Siguen la convención
/// de Laravel: cada cosa es un recurso (`session`, `email-change`…) y el verbo
/// HTTP dice qué se hace con él.
///
/// Los métodos reciben el validador ya validado: solo envían su `toJson`.
class UserApi {
  UserApi(this._api);

  final ApiClient _api;

  static const _auth = '/api/users/auth';

  /// `200` con el usuario, o `202` si pide segundo factor.
  Future<LoginResult> login(UserLoginValidator form) async =>
      _loginResult(await _api.post('$_auth/session', form.toJson()));

  /// Igual que [login]. `404` si ese Google no tiene cuenta (debe registrarse) y
  /// `409` si su email ya tiene cuenta (debe entrar con contraseña y vincularlo).
  Future<LoginResult> googleLogin(GoogleLoginValidator form) async =>
      _loginResult(await _api.post('$_auth/google-session', form.toJson()));

  /// Envía por WhatsApp un código para entrar sin contraseña a [phone] (con
  /// código de país). Responde `202` exista o no la cuenta.
  Future<void> sendWhatsAppCode(String phone, {bool remember = false}) async {
    await _api.post('$_auth/whatsapp-code', {'phone': phone, 'remember': remember});
  }

  /// Entra con el código de [sendWhatsAppCode]. Como [login]: si la cuenta
  /// tiene segundo factor responde `202` y el código va por correo.
  Future<LoginResult> loginWhatsApp(String phone, CodeValidator code) async =>
      _loginResult(await _api.post('$_auth/whatsapp-session', {'phone': phone, ...code.toJson()}));

  Future<SessionUser> loginTwoFactor(LoginTwoFactorValidator form) async =>
      _user(await _api.post('$_auth/two-factor-challenge', form.toJson()));

  /// Reenvía el código; con [method] cambia de canal.
  Future<TwoFactorChallenge> resendTwoFactor(String challenge, {TwoFactorMethod? method}) async {
    final res = await _api.put('$_auth/two-factor-challenge', {
      'challenge': challenge,
      if (method != null) 'method': method.name,
    });
    return TwoFactorChallenge.fromJson(res.json);
  }

  Future<SessionUser> register(UserRegisterValidator form) async =>
      _user(await _api.post('$_auth/registration', form.toJson()));

  /// `true` si el dato del registro está libre, `false` si ya es de otra cuenta (`409`).
  Future<bool> registerAvailable(RegisterAvailableValidator form) async {
    try {
      await _api.post('$_auth/availability', form.toJson());
      return true;
    } on ApiException catch (e) {
      if (e.status == 409) return false;
      rethrow;
    }
  }

  /// Crea la cuenta con el correo de Google (ya verificado). `409` si ese correo
  /// ya tiene cuenta.
  Future<SessionUser> googleRegister(GoogleRegisterValidator form) async =>
      _user(await _api.post('$_auth/google-registration', form.toJson()));

  /// Usuario de la sesión actual, o `null` si no hay sesión o venció.
  Future<SessionUser?> me() async {
    try {
      return _user(await _api.get('$_auth/session'));
    } on ApiException catch (e) {
      if (e.status == 401) return null;
      rethrow;
    }
  }

  Future<void> logout() async {
    await _api.delete('$_auth/session');
  }

  // == Recuperar contraseña (sin sesión) =====================================

  /// Envía el enlace (email) o el código (WhatsApp) y responde por dónde, exista
  /// o no la cuenta. `429` si pidió demasiados.
  Future<TwoFactorMethod> forgotPassword(ForgotPasswordValidator form) async {
    final res = await _api.post('$_auth/password-reset', form.toJson());
    return TwoFactorMethod.tryParse(res.json['method']) ?? TwoFactorMethod.email;
  }

  /// Con el código de WhatsApp. Cierra todas las sesiones, también la actual.
  /// `404` si el código no es correcto o venció; `410` si el teléfono cambió.
  Future<void> resetPasswordCode(ResetPasswordCodeValidator form) async {
    await _api.put('$_auth/phone-password-reset', form.toJson());
  }

  // == Cuenta (con sesión) ====================================================
  // Las que cambian algo responden el usuario actualizado. `403` si la
  // contraseña no es correcta.

  /// El correo nuevo queda en `pendingEmail` hasta que abra el enlace que le llega.
  /// `409` si ya es de otra cuenta.
  Future<SessionUser> changeEmail(ChangeEmailValidator form) async =>
      _user(await _api.post('$_auth/email-change', form.toJson()));

  Future<SessionUser> cancelEmailChange() async => _user(await _api.delete('$_auth/email-change'));

  Future<void> resendVerifyEmail() async {
    await _api.post('$_auth/email-verification');
  }

  /// El teléfono nuevo queda en `pendingPhone` hasta [confirmPhoneChange].
  /// `409` si ya es de otra cuenta.
  Future<SessionUser> changePhone(ChangePhoneValidator form) async =>
      _user(await _api.post('$_auth/phone-change', form.toJson()));

  /// Con el código que llegó al teléfono nuevo.
  Future<SessionUser> confirmPhoneChange(CodeValidator form) async =>
      _user(await _api.put('$_auth/phone-change', form.toJson()));

  Future<SessionUser> cancelPhoneChange() async => _user(await _api.delete('$_auth/phone-change'));

  /// Con el código que llegó por WhatsApp al teléfono actual.
  Future<SessionUser> verifyPhone(CodeValidator form) async =>
      _user(await _api.put('$_auth/phone-verification', form.toJson()));

  Future<void> resendVerifyPhone() async {
    await _api.post('$_auth/phone-verification');
  }

  /// Cierra las demás sesiones; la actual sigue abierta.
  Future<void> changePassword(ChangePasswordValidator form) async {
    await _api.put('$_auth/password', form.toJson());
  }

  /// `422` si el método no está verificado o la app no está confirmada.
  Future<SessionUser> updateTwoFactor(TwoFactorValidator form) async =>
      _user(await _api.put('$_auth/two-factor', form.toJson()));

  /// También borra la app de autenticación.
  Future<SessionUser> disableTwoFactor(PasswordValidator form) async =>
      _user(await _api.delete('$_auth/two-factor', form.toJson()));

  /// Secreto nuevo para la app; sirve después de [confirmTotp].
  /// `409` si la app es el método actual.
  Future<TotpSetup> setupTotp(PasswordValidator form) async =>
      TotpSetup.fromJson((await _api.post('$_auth/totp', form.toJson())).json);

  Future<SessionUser> confirmTotp(CodeValidator form) async => _user(await _api.put('$_auth/totp', form.toJson()));

  /// Vincula la cuenta de Google del [idToken] para entrar con ella. `409` si
  /// ya tiene una o si ese Google es de otra cuenta.
  Future<SessionUser> linkGoogle(String idToken, PasswordValidator form) async =>
      _user(await _api.post('$_auth/google-account', {'id_token': idToken, ...form.toJson()}));

  Future<SessionUser> unlinkGoogle(PasswordValidator form) async =>
      _user(await _api.delete('$_auth/google-account', form.toJson()));

  /// Sesiones abiertas (dispositivos), la más activa primero.
  Future<List<Device>> devices() async {
    final res = await _api.get('$_auth/devices');
    return [for (final d in res.body! as List<Object?>) Device.fromJson(d! as Map<String, Object?>)];
  }

  /// Cierra la sesión [id] de [devices].
  Future<void> closeDevice(String id) async {
    await _api.delete('$_auth/devices/$id');
  }

  /// Cierra todas las sesiones, también la actual.
  Future<void> logoutEverywhere() async {
    await _api.delete('$_auth/devices');
  }

  /// Borra la cuenta y cierra todas las sesiones.
  Future<void> deleteAccount(PasswordValidator form) async {
    await _api.delete('$_auth/account', form.toJson());
  }

  static LoginResult _loginResult(ApiResponse res) => res.status == 202
      ? TwoFactorRequired(TwoFactorChallenge.fromJson(res.json))
      : LoggedIn(SessionUser.fromJson(res.json));

  static SessionUser _user(ApiResponse res) => SessionUser.fromJson(res.json);
}

/// Una sesión abierta del usuario.
final class Device {
  const Device({required this.id, required this.lastActivity, required this.current, this.ipAddress, this.userAgent});

  factory Device.fromJson(Map<String, Object?> json) => Device(
    id: json['id']! as String,
    ipAddress: json['ip_address'] as String?,
    userAgent: json['user_agent'] as String?,
    lastActivity: DateTime.parse(json['last_activity']! as String),
    current: json['current'] as bool? ?? false,
  );

  /// Sirve solo para cerrarla con [UserApi.closeDevice].
  final String id;
  final String? ipAddress;
  final String? userAgent;
  final DateTime lastActivity;

  /// La de este dispositivo.
  final bool current;
}
