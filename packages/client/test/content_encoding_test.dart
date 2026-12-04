@TestOn('vm')
library;

import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:client/client.dart';
import 'package:client/src/content_encoding.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:test/test.dart';

final _base = Uri.parse('https://spa.test');
final _json = utf8.encode(jsonEncode({'cliente': 'Ñandú', 'precio': 250}));

http.Response _res(List<int> body, {String? encoding, int status = 200}) =>
    http.Response.bytes(body, status, headers: {'content-type': 'application/json', 'content-encoding': ?encoding});

void main() {
  group('decodeContent', () {
    test('gzip comprimido se descomprime', () {
      expect(decodeContent('gzip', Uint8List.fromList(gzip.encode(_json))), _json);
    });

    test('gzip que ya llegó descomprimido se deja igual', () {
      expect(decodeContent('gzip', _json), _json);
    });

    test('deflate (zlib) se descomprime', () {
      expect(decodeContent('deflate', Uint8List.fromList(zlib.encode(_json))), _json);
    });

    test('sin content-encoding, identity o desconocido se deja igual', () {
      expect(decodeContent(null, _json), _json);
      expect(decodeContent('identity', _json), _json);
      expect(decodeContent('br', _json), _json);
    });

    test('gzip roto se deja como llegó', () {
      final roto = Uint8List.fromList([0x1f, 0x8b, 0x08, 0x00, 0x01, 0x02]);
      expect(decodeContent('gzip', roto), roto);
    });
  });

  test('fetch descomprime una respuesta gzip', () async {
    final client = MockClient((_) async => _res(gzip.encode(_json), encoding: 'gzip'));
    final res = await fetch('/api/x', baseUrl: _base, client: client);
    expect(res.json, {'cliente': 'Ñandú', 'precio': 250});
  });

  test('fetch descomprime también los errores', () async {
    final body = utf8.encode(
      jsonEncode({
        'message': 'The cliente field is required.',
        'errors': {
          'cliente': ['The cliente field is required.'],
        },
      }),
    );
    final client = MockClient((_) async => _res(gzip.encode(body), encoding: 'gzip', status: 422));
    await expectLater(
      fetch('/api/x', baseUrl: _base, client: client),
      throwsA(isA<ApiException>().having((e) => e.fields, 'fields', {'cliente': 'The cliente field is required.'})),
    );
  });

  test('ApiClient descomprime y lee UTF-8 aunque falte el charset', () async {
    final api = ApiClient(
      baseUrl: _base,
      httpClient: MockClient((_) async => _res(gzip.encode(_json), encoding: 'gzip')),
    );
    expect((await api.get('/api/x')).json, {'cliente': 'Ñandú', 'precio': 250});
  });

  test('con un servidor real que comprime no descomprime dos veces', () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0)
      ..autoCompress = true;
    addTearDown(() => server.close(force: true));
    final grande = {
      'citas': List.generate(200, (i) => {'id': i, 'cliente': 'Cliente $i', 'servicio': 'Manicura gel'}),
    };
    server.listen((req) {
      req.response
        ..headers.contentType = ContentType.json
        ..write(jsonEncode(grande));
      req.response.close();
    });

    final url = Uri.parse('http://127.0.0.1:${server.port}/');
    final raw = await (HttpClient()..autoUncompress = false).getUrl(url).then((r) {
      r.headers.set('accept-encoding', 'gzip');
      return r.close();
    });
    expect(raw.headers.value('content-encoding'), 'gzip', reason: 'el servidor de prueba debe comprimir');
    await raw.drain<void>();

    final res = await fetch('/', baseUrl: url, client: http.Client());
    expect(res.json, grande);
  });
}
