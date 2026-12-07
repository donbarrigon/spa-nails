import 'dart:convert';
import 'dart:typed_data';

import 'package:http/http.dart' as http;

import 'api_exception.dart';
import 'content_encoding.dart';

/// Respuesta correcta (`2xx`) de la API, con el body ya decodificado.
final class ApiResponse {
  const ApiResponse(this.status, this.body);

  final int status;
  final Object? body;

  Map<String, Object?> get json => body as Map<String, Object?>;
}

/// Habla JSON con el backend y lleva sus cookies, para mobile y escritorio.
///
/// En el navegador las cookies las maneja el navegador. Fuera de él no hay
/// quien las guarde, así que este cliente las lee de cada `Set-Cookie` y las
/// reenvía en `Cookie`: la de sesión, la de "Recordarme" y `XSRF-TOKEN`.
///
/// La API de Laravel protege contra CSRF todo lo que no es `GET`: este cliente
/// manda el valor de `XSRF-TOKEN` en el header `X-XSRF-TOKEN`. Si todavía no
/// tiene esa cookie, la pide antes a `/api/csrf-cookie`.
class ApiClient {
  ApiClient({required this.baseUrl, http.Client? httpClient, this.headers = const {}})
    : _http = httpClient ?? http.Client(),
      _browser = false;

  /// Para el navegador: las cookies las manda el navegador y el token CSRF
  /// va en [headers] (`x-csrf-token` del `<meta>` de la página).
  ApiClient.browser({required this.baseUrl, http.Client? httpClient, this.headers = const {}})
    : _http = httpClient ?? http.Client(),
      _browser = true;

  final bool _browser;

  /// Cookie con el token CSRF; Laravel la renueva en cada respuesta.
  static const xsrfCookie = 'XSRF-TOKEN';

  final Uri baseUrl;
  final http.Client _http;

  /// Headers extra en cada request (ej. `accept-language`).
  final Map<String, String> headers;

  final _cookies = <String, String>{};

  /// Se llama cuando cambian las cookies que hay que guardar ([cookies]):
  /// login, logout o cuando el backend las renueva.
  void Function(String? cookies)? onCookiesChanged;

  /// Las cookies de la sesión como un header `Cookie` (`a=1; b=2`), para
  /// guardarlas en el dispositivo; `null` sin cookies. No incluye
  /// `XSRF-TOKEN`, que se pide de nuevo cuando hace falta.
  String? get cookies {
    final saved = [
      for (final MapEntry(:key, :value) in _cookies.entries)
        if (key != xsrfCookie) '$key=$value',
    ];
    return saved.isEmpty ? null : saved.join('; ');
  }

  /// Restaura las cookies guardadas con [cookies]; `null` las borra todas.
  set cookies(String? header) {
    _cookies.clear();
    for (final pair in header?.split(';') ?? const <String>[]) {
      final at = pair.indexOf('=');
      if (at > 0) _cookies[pair.substring(0, at).trim()] = pair.substring(at + 1).trim();
    }
  }

  Future<ApiResponse> get(String path) => _send('GET', path);

  Future<ApiResponse> post(String path, [Map<String, Object?>? body]) => _send('POST', path, body);

  Future<ApiResponse> put(String path, [Map<String, Object?>? body]) => _send('PUT', path, body);

  Future<ApiResponse> delete(String path, [Map<String, Object?>? body]) => _send('DELETE', path, body);

  /// Sube un archivo como `multipart/form-data` en el campo [field], con los
  /// demás campos del formulario en [fields].
  Future<ApiResponse> upload(
    String path, {
    String method = 'PUT',
    required String field,
    required Uint8List bytes,
    required String filename,
    Map<String, String> fields = const {},
  }) {
    final request = http.MultipartRequest(method, baseUrl.resolve(path))
      ..fields.addAll(fields)
      ..files.add(http.MultipartFile.fromBytes(field, bytes, filename: filename));
    return _sendRequest(request);
  }

  /// Descarga un archivo (ej. una foto del chat) con la sesión. Lanza
  /// [ApiException] si el estado es `>= 400`.
  Future<Uint8List> download(String path) async {
    final request = http.Request('GET', baseUrl.resolve(path))..headers.addAll(headers);
    if (_cookies.isNotEmpty) {
      request.headers['cookie'] = _cookies.entries.map((c) => '${c.key}=${c.value}').join('; ');
    }
    final http.Response response;
    try {
      response = await http.Response.fromStream(await _http.send(request));
    } on Exception catch (e) {
      throw ApiException.network(e.toString());
    }
    if (response.statusCode >= 400) throw ApiException.fromBody(response.statusCode, null);
    return response.bodyBytes;
  }

  /// El header `Cookie` de la sesión, para `Image.network` y descargas
  /// fuera de este cliente; vacío en el navegador.
  Map<String, String> get sessionHeaders => {
    if (_cookies.isNotEmpty) 'cookie': _cookies.entries.map((c) => '${c.key}=${c.value}').join('; '),
  };

  void close() => _http.close();

  Future<ApiResponse> _send(String method, String path, [Map<String, Object?>? body]) {
    final request = http.Request(method, baseUrl.resolve(path));
    if (body != null) {
      request.headers['content-type'] = 'application/json';
      request.body = jsonEncode(body);
    }
    return _sendRequest(request);
  }

  Future<ApiResponse> _sendRequest(http.BaseRequest request) async {
    if (!_browser && request.method != 'GET' && !_cookies.containsKey(xsrfCookie)) {
      await get('/api/csrf-cookie');
    }

    request.headers
      ..addAll(headers)
      // Así Laravel también responde los errores (401, 422…) en JSON.
      ..['accept'] = 'application/json';
    if (_cookies.isNotEmpty) {
      request.headers['cookie'] = _cookies.entries.map((c) => '${c.key}=${c.value}').join('; ');
    }
    if (_cookies[xsrfCookie] case final token?) {
      request.headers['x-xsrf-token'] = Uri.decodeComponent(token);
    }

    final http.Response response;
    try {
      response = await http.Response.fromStream(await _http.send(request));
    } on Exception catch (e) {
      throw ApiException.network(e.toString());
    }

    _readCookies(response.headers['set-cookie']);

    // JSON siempre es UTF-8; `response.body` usaría latin1 si falta el charset.
    final bytes = decodeContent(response.headers['content-encoding'], response.bodyBytes);
    final decoded = bytes.isEmpty ? null : _decode(utf8.decode(bytes, allowMalformed: true));
    if (response.statusCode >= 400) {
      throw ApiException.fromBody(response.statusCode, decoded);
    }
    return ApiResponse(response.statusCode, decoded);
  }

  static Object? _decode(String body) {
    try {
      return jsonDecode(body);
    } on FormatException {
      return body;
    }
  }

  /// `package:http` une varios `Set-Cookie` con comas. Se separan por la coma
  /// que va antes de `nombre=`: la de `Expires=Wed, 21 Oct …` no la tiene.
  void _readCookies(String? header) {
    if (header == null) return;
    final before = cookies;

    for (final cookie in header.split(RegExp(r',(?=\s*[^;,=\s]+=)'))) {
      final [pair, ...attributes] = cookie.split(';');
      final at = pair.indexOf('=');
      if (at <= 0) continue;
      final name = pair.substring(0, at).trim();
      final value = pair.substring(at + 1).trim();

      final cleared =
          value.isEmpty || attributes.any((a) => RegExp(r'^\s*max-age=(0|-\d+)\s*$', caseSensitive: false).hasMatch(a));
      if (cleared) {
        _cookies.remove(name);
      } else {
        _cookies[name] = value;
      }
    }

    final after = cookies;
    if (after != before) onCookiesChanged?.call(after);
  }
}
