import 'dart:typed_data';

import 'package:shared/shared.dart';

import 'api_client.dart';

/// Rutas `/api/users/profile/...`. Responden el usuario de la sesión actualizado.
///
/// Los métodos reciben el validador ya validado: solo envían su `toJson`.
class ProfileApi {
  ProfileApi(this._api);

  final ApiClient _api;

  /// Datos personales. `409` si el nombre de usuario ya es de otra cuenta.
  Future<SessionUser> update(UpdateProfileValidator form) async =>
      _user(await _api.put('/api/users/profile', form.toJson()));

  Future<SessionUser> updatePreferences(PreferencesValidator form) async =>
      _user(await _api.put('/api/users/profile/preferences', form.toJson()));

  /// Por dónde recibe avisos de sus citas y promociones.
  Future<SessionUser> updateNotices(NoticeSettings settings) async =>
      _user(await _api.put('/api/users/profile/notifications', settings.toJson()));

  /// Foto de perfil: JPG, PNG o WebP de hasta 2 MB.
  Future<SessionUser> updateAvatar(Uint8List bytes, String filename) async =>
      _user(await _api.upload(ProfileImage.avatar.path, field: 'avatar', bytes: bytes, filename: filename));

  Future<SessionUser> deleteAvatar() async => _user(await _api.delete(ProfileImage.avatar.path));

  /// Imagen de fondo: JPG, PNG o WebP de hasta 5 MB.
  Future<SessionUser> updateBanner(Uint8List bytes, String filename) async =>
      _user(await _api.upload(ProfileImage.banner.path, field: 'banner', bytes: bytes, filename: filename));

  Future<SessionUser> deleteBanner() async => _user(await _api.delete(ProfileImage.banner.path));

  static SessionUser _user(ApiResponse res) => SessionUser.fromJson(res.json);
}

/// Las dos imágenes del perfil, con lo que comparten mobile y web.
enum ProfileImage {
  avatar(maxMb: 2),
  banner(maxMb: 5);

  const ProfileImage({required this.maxMb});

  /// Tamaño máximo que acepta el backend.
  final int maxMb;

  String get path => '/api/users/profile/$name';

  /// Campo del multipart: igual al nombre.
  String get field => name;
}
