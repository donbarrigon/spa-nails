import 'package:client/client.dart';
import 'package:flutter/foundation.dart';

import '../../../core/bloc/bloc.dart';
import '../../../core/google_auth.dart';
import '../../../core/session_storage.dart';
import 'session_event.dart';
import 'session_state.dart';

export 'session_event.dart';
export 'session_state.dart';

/// Sesión de toda la app. Vive encima de `MaterialApp`.
///
/// Las cookies solo se guardan en el dispositivo con "Recordarme"; sin eso queda
/// en memoria y al cerrar la app se pierden (y al abrir se ofrece el login).
class SessionBloc extends Bloc<SessionEvent, SessionState> {
  SessionBloc({
    required this._api,
    required this._userApi,
    required this._storage,
    required this._google,
    this._beforeLogout,
  }) : super(const SessionChecking()) {
    _api.onCookiesChanged = (cookies) => add(SessionCookieChanged(cookies));
  }

  final ApiClient _api;
  final UserApi _userApi;
  final SessionStorage _storage;
  final GoogleAuth _google;

  /// Corre con la sesión todavía abierta (ej. dar de baja el push del celular).
  final Future<void> Function()? _beforeLogout;

  @override
  Stream<SessionState> mapEventToState(SessionEvent event) async* {
    switch (event) {
      case SessionChecked():
        yield* _check();

      case SessionStarted(:final user, :final remember):
        final cookies = _api.cookies;
        if (remember && cookies != null) {
          await _storage.write(cookies);
        } else {
          await _storage.clear();
        }
        yield SessionActive(user, remember: remember);

      case SessionCookieChanged(:final cookie):
        if (state case SessionActive(remember: true) when cookie != null) {
          await _storage.write(cookie);
        }

      case SessionUserUpdated(:final user):
        if (state case SessionActive(:final remember)) {
          yield SessionActive(user, remember: remember);
        }

      case SessionRefreshRequested():
        yield* _refresh();

      case SessionLogoutRequested():
        await _beforeLogout?.call().catchError((Object e) => debugPrint('before logout: $e'));
        try {
          await _userApi.logout();
        } on ApiException catch (e) {
          // Sin red igual se cierra en el dispositivo; el backend la vence sola.
          debugPrint('logout: $e');
        }
        _api.cookies = null;
        await _storage.clear();
        await _google.signOut().catchError((Object e) => debugPrint('google signOut: $e'));
        yield const SessionGuest();
    }
  }

  Stream<SessionState> _check() async* {
    if (state is! SessionChecking) yield const SessionChecking();

    _api.cookies ??= await _storage.read();
    if (_api.cookies == null) {
      yield const SessionGuest(promptLogin: true);
      return;
    }

    try {
      final user = await _userApi.me();
      if (user != null) {
        yield SessionActive(user, remember: true);
        return;
      }
      // Venció o la cerraron desde otro dispositivo.
      _api.cookies = null;
      await _storage.clear();
      yield const SessionGuest(promptLogin: true);
    } on ApiException catch (e) {
      debugPrint('session check: $e');
      yield const SessionGuest(offline: true);
    }
  }

  /// Como [_check] pero solo con sesión activa y sin pasar por [SessionChecking]:
  /// sin red se queda con el usuario que tenía.
  Stream<SessionState> _refresh() async* {
    if (state is! SessionActive) return;
    try {
      final user = await _userApi.me();
      // Pudo cerrar sesión mientras esperaba la respuesta.
      if (state case SessionActive(:final remember)) {
        if (user != null) {
          yield SessionActive(user, remember: remember);
        } else {
          // Venció o la cerraron desde otro dispositivo.
          _api.cookies = null;
          await _storage.clear();
          yield const SessionGuest(promptLogin: true);
        }
      }
    } on ApiException catch (e) {
      debugPrint('session refresh: $e');
    }
  }
}
