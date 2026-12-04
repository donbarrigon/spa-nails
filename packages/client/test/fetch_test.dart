import 'dart:convert';

import 'package:client/client.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:test/test.dart';

final _base = Uri.parse('https://spa.test');

void main() {
  test('pide y manda JSON', () async {
    late http.Request seen;
    final client = MockClient((r) async {
      seen = r;
      return http.Response('{"ok":true}', 200, headers: {'content-type': 'application/json; charset=utf-8'});
    });

    final res = await fetch('/api/x', method: 'POST', body: {'a': 1}, baseUrl: _base, client: client);

    expect(seen.url, Uri.parse('https://spa.test/api/x'));
    expect(seen.headers['accept'], 'application/json');
    expect(seen.headers['content-type'], startsWith('application/json'));
    expect(jsonDecode(seen.body), {'a': 1});
    expect(res.status, 200);
    expect(res.json, {'ok': true});
  });

  test('cookies y headers propios', () async {
    late http.Request seen;
    final client = MockClient((r) async {
      seen = r;
      return http.Response('{"n":1}', 201, headers: {'content-type': 'application/json'});
    });

    final res = await fetch(
      '/api/x',
      method: 'PUT',
      body: {'a': 'ñ'},
      cookies: {'forge_session': 'abc', 'b': '2'},
      headers: {'x-csrf-token': 't', 'accept': 'text/plain'},
      baseUrl: _base,
      client: client,
    );

    expect(seen.headers['content-type'], startsWith('application/json'));
    expect(jsonDecode(seen.body), {'a': 'ñ'});
    expect(seen.headers['cookie'], 'forge_session=abc; b=2');
    expect(seen.headers['x-csrf-token'], 't');
    expect(seen.headers['accept'], 'text/plain', reason: 'los headers propios reemplazan a los de por defecto');
    expect(res.json, {'n': 1});
  });

  test('sin body no manda content-type', () async {
    late http.Request seen;
    final client = MockClient((r) async {
      seen = r;
      return http.Response('', 204);
    });

    final res = await fetch('/api/x', baseUrl: _base, client: client);

    expect(seen.method, 'GET');
    expect(seen.headers.containsKey('content-type'), isFalse);
    expect(res.body, isNull);
  });

  test('error de validación de Laravel', () async {
    final client = MockClient(
      (_) async => http.Response(
        jsonEncode({
          'message': 'The email has already been taken. (and 1 more error)',
          'errors': {
            'email': ['The email has already been taken.', 'The email field must be a valid email address.'],
            'extras.0.price': ['The extras.0.price field must be at least 0.'],
          },
        }),
        422,
        headers: {'content-type': 'application/json'},
      ),
    );

    await expectLater(
      fetch('/api/x', baseUrl: _base, client: client),
      throwsA(
        isA<ApiException>()
            .having((e) => e.status, 'status', 422)
            .having((e) => e.message, 'message', 'The email has already been taken. (and 1 more error)')
            .having((e) => e.fields, 'fields', {
              'email': 'The email has already been taken.',
              'extras.0.price': 'The extras.0.price field must be at least 0.',
            }),
      ),
    );
  });

  test('error sin campos de Laravel', () async {
    final client = MockClient(
      (_) async => http.Response('{"message":"Unauthenticated."}', 401, headers: {'content-type': 'application/json'}),
    );

    await expectLater(
      fetch('/api/x', baseUrl: _base, client: client),
      throwsA(
        isA<ApiException>()
            .having((e) => e.status, 'status', 401)
            .having((e) => e.message, 'message', 'Unauthenticated.')
            .having((e) => e.fields, 'fields', isEmpty),
      ),
    );
  });

  test('error sin body JSON', () async {
    final client = MockClient((_) async => http.Response('Bad Gateway', 502));

    await expectLater(
      fetch('/api/x', baseUrl: _base, client: client),
      throwsA(
        isA<ApiException>().having((e) => e.status, 'status', 502).having((e) => e.message, 'message', 'HTTP 502'),
      ),
    );
  });

  test('sin conexión', () async {
    final client = MockClient((_) async => throw const SocketLikeException());

    await expectLater(
      fetch('/api/x', baseUrl: _base, client: client),
      throwsA(isA<ApiException>().having((e) => e.isNetwork, 'isNetwork', isTrue)),
    );
  });
}

class SocketLikeException implements Exception {
  const SocketLikeException();
}
