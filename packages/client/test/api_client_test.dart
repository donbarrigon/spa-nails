import 'dart:convert';
import 'dart:typed_data';

import 'package:client/client.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:shared/shared.dart';
import 'package:test/test.dart';

const _user = {
  'id': {r'$oid': '6650f0c2a1b2c3d4e5f60718'},
  'nickname': 'ana.perez',
  'name': 'Ana Pérez',
  'avatar': '',
  'email': 'ana@correo.com',
  'phone': '+573001234567',
  'roles': <String>[],
  'permissions': <String>[],
  'created_at': '2026-11-16T10:00:00Z',
  'updated_at': '2026-11-16T10:00:00Z',
};

ApiClient _client(http.Response Function(http.Request) handler) =>
    ApiClient(baseUrl: Uri.parse('https://api.test'), httpClient: MockClient((r) async => handler(r)));

void main() {
  test('pide la cookie XSRF antes de enviar, y la devuelve en X-XSRF-TOKEN', () async {
    final seen = <String>[];
    final api = _client((r) {
      seen.add('${r.method} ${r.url.path} ${r.headers['x-xsrf-token']} ${r.headers['cookie']}');
      if (r.url.path == '/api/csrf-cookie') {
        return http.Response(
          '',
          204,
          headers: {'set-cookie': 'XSRF-TOKEN=ab%3D%3D; Path=/; Max-Age=7200, mr_nails_session=s1; Path=/; HttpOnly'},
        );
      }
      return http.Response(
        jsonEncode(_user),
        200,
        headers: {
          'set-cookie': 'XSRF-TOKEN=cd; Path=/; Expires=Wed, 21 Oct 2026 07:28:00 GMT, mr_nails_session=s2; Path=/; HttpOnly, remember_web=r1; Path=/',
        },
      );
    });
    final saved = <String?>[];
    api.onCookiesChanged = saved.add;

    await UserApi(api).login(UserLoginValidator(user: 'ana@correo.com', password: 'secreta123'));
    await UserApi(api).logout();

    expect(seen, [
      'GET /api/csrf-cookie null null',
      'POST /api/users/auth/session ab== XSRF-TOKEN=ab%3D%3D; mr_nails_session=s1',
      'DELETE /api/users/auth/session cd XSRF-TOKEN=cd; mr_nails_session=s2; remember_web=r1',
    ]);
    // XSRF-TOKEN no se guarda: se pide de nuevo al abrir la app.
    expect(saved, ['mr_nails_session=s1', 'mr_nails_session=s2; remember_web=r1']);
  });

  test('restaura las cookies guardadas y borra las que vencen', () async {
    final api = _client(
      (_) => http.Response('', 204, headers: {'set-cookie': 'remember_web=; Path=/; Max-Age=0, XSRF-TOKEN=x; Path=/'}),
    )..cookies = 'mr_nails_session=s1; remember_web=r1';

    await api.get('/api/users/auth/session');

    expect(api.cookies, 'mr_nails_session=s1');
    api.cookies = null;
    expect(api.cookies, isNull);
  });

  test('pide JSON', () async {
    final api = _client((r) {
      expect(r.headers['accept'], 'application/json');
      return http.Response(jsonEncode(_user), 200);
    });
    await UserApi(api).me();
  });

  test('202 del login es segundo factor', () async {
    final api = _client(
      (_) => http.Response(jsonEncode({'challenge': 'f' * 64, 'method': 'email', 'expires_in': 600}), 202),
    );

    final result = await UserApi(api).login(UserLoginValidator(user: 'a@b.co', password: 'x'));

    expect(result, isA<TwoFactorRequired>());
    expect((result as TwoFactorRequired).challenge.method, TwoFactorMethod.email);
  });

  test('422 trae el primer error de cada campo', () async {
    final api = _client(
      (_) => http.Response(
        jsonEncode({
          'message': 'The email field is required. (and 1 more error)',
          'errors': {
            'email': ['The email field is required.', 'other'],
          },
        }),
        422,
      ),
    );

    await expectLater(
      UserApi(api).logout(),
      throwsA(
        isA<ApiException>().having((e) => e.status, 'status', 422).having((e) => e.fields, 'fields', {
          'email': 'The email field is required.',
        }),
      ),
    );
  });

  test('me() con 401 es null, no error', () async {
    final api = _client((_) => http.Response('{"status":401,"message":"Unauthorized"}', 401));
    expect(await UserApi(api).me(), isNull);
  });

  test('sin conexión es ApiException.network', () async {
    final api = ApiClient(
      baseUrl: Uri.parse('https://api.test'),
      httpClient: MockClient((_) => throw http.ClientException('Connection refused')),
    );
    await expectLater(UserApi(api).me(), throwsA(isA<ApiException>().having((e) => e.isNetwork, 'isNetwork', isTrue)));
  });

  test('ProfileApi envía PUT a las rutas de perfil y lee el usuario', () async {
    final seen = <String>[];
    final api = _client((r) {
      if (r.url.path != '/api/csrf-cookie') seen.add('${r.method} ${r.url.path} ${r.body}');
      return http.Response(
        jsonEncode({
          ..._user,
          'preferences': {'theme': 'dark'},
        }),
        200,
      );
    });

    final user = await ProfileApi(api).updatePreferences(PreferencesValidator(theme: ThemePreference.dark));
    await ProfileApi(api).update(UpdateProfileValidator(nickname: 'ana.perez', name: 'Ana Pérez'));

    expect(user.theme, ThemePreference.dark);
    expect(seen.first, 'PUT /api/users/profile/preferences {"theme":"dark"}');
    expect(seen.last, startsWith('PUT /api/users/profile {"nickname":"ana.perez"'));
  });

  test('sube el avatar como multipart con la cookie de sesión', () async {
    final api = _client((r) {
      expect(r.method, 'PUT');
      expect(r.url.path, '/api/users/profile/avatar');
      expect(r.headers['content-type'], startsWith('multipart/form-data; boundary='));
      expect(r.headers['cookie'], 'mr_nails_session=abc123; XSRF-TOKEN=t');
      final body = latin1.decode(r.bodyBytes);
      expect(body, contains('name="avatar"; filename="yo.png"'));
      expect(body, contains('PNGDATA'));
      return http.Response(jsonEncode({..._user, 'avatar': '/storage/images/avatars/a.png'}), 200);
    })..cookies = 'mr_nails_session=abc123; XSRF-TOKEN=t';

    final user = await ProfileApi(api).updateAvatar(Uint8List.fromList(utf8.encode('PNGDATA')), 'yo.png');

    expect(user.avatar, '/storage/images/avatars/a.png');
  });

  test('los errores de imagen van como mensaje general', () {
    const tooBig = 'El campo banner no puede pesar más de 5120 kilobytes.';
    expect(ProfileErrors.of(const ApiException(422, tooBig, fields: {'banner': tooBig})), (
      tooBig,
      const <String, String>{},
    ));
    expect(ProfileErrors.of(const ApiException(413, 'Content Too Large')).$1, 'La imagen es demasiado grande.');
  });

  test('ApiErrors muestra el mensaje del servidor salvo sin red, en 5xx o con campos', () {
    expect(ApiErrors.of(const ApiException(401, 'No has iniciado sesión.')), 'No has iniciado sesión.');
    expect(ApiErrors.of(const ApiException.network('SocketException')), ApiErrors.network);
    expect(ApiErrors.of(const ApiException(500, 'Error del servidor')), ApiErrors.server);
    expect(ApiErrors.of(const ApiException(502, 'HTTP 502')), ApiErrors.server);
    expect(ApiErrors.of(const ApiException(404, 'HTTP 404')), ApiErrors.generic);
    expect(
      ApiErrors.of(const ApiException(422, 'El campo correo electrónico es obligatorio.', fields: {'email': 'x'})),
      ApiErrors.checkFields,
    );
  });
}
