import 'dart:convert';
import 'dart:typed_data';

import 'package:http/http.dart' as http;

import 'api_client.dart' show ApiResponse;
import 'api_exception.dart';
import 'content_encoding.dart';

const _json = 'application/json';

/// Hace un request al backend en JSON y devuelve el body ya decodificado.
///
/// - `path`: relativo a [baseUrl] (por defecto la página actual en el
///   navegador), ej. `/api/users/auth/session`. También acepta una URL completa.
/// - `headers`: se agregan (o reemplazan) a los de por defecto.
/// - `cookies`: se envían en `cookie`. Solo fuera del navegador: el navegador
///   no deja poner ese header y manda las suyas solo.
///
/// La respuesta se descomprime si sigue comprimida (`content-encoding` gzip o
/// deflate) y se decodifica según su `content-type` (JSON o texto). Si el estado es `>= 400` lanza [ApiException]; sin conexión,
/// [ApiException.network].
Future<ApiResponse> fetch(
  String path, {
  String method = 'GET',
  Object? body,
  Map<String, String> headers = const {},
  Map<String, String> cookies = const {},
  Uri? baseUrl,
  http.Client? client,
}) async {
  final request = http.Request(method, (baseUrl ?? Uri.base).resolve(path))..headers['accept'] = _json;
  if (body != null) {
    request
      ..headers['content-type'] = _json
      ..bodyBytes = utf8.encode(jsonEncode(body));
  }
  return _send(request, headers: headers, cookies: cookies, client: client);
}

/// Como [fetch], pero sube un archivo como `multipart/form-data` en el campo
/// [field]. La respuesta se pide en JSON.
Future<ApiResponse> upload(
  String path, {
  String method = 'PUT',
  required String field,
  required Uint8List bytes,
  required String filename,
  Map<String, String> headers = const {},
  Map<String, String> cookies = const {},
  Uri? baseUrl,
  http.Client? client,
}) {
  final request = http.MultipartRequest(method, (baseUrl ?? Uri.base).resolve(path))
    ..headers['accept'] = _json
    ..files.add(http.MultipartFile.fromBytes(field, bytes, filename: filename));
  return _send(request, headers: headers, cookies: cookies, client: client);
}

Future<ApiResponse> _send(
  http.BaseRequest request, {
  required Map<String, String> headers,
  required Map<String, String> cookies,
  http.Client? client,
}) async {
  if (cookies.isNotEmpty) {
    request.headers['cookie'] = cookies.entries.map((c) => '${c.key}=${c.value}').join('; ');
  }
  request.headers.addAll(headers);

  final http_ = client ?? http.Client();
  final http.Response response;
  try {
    response = await http.Response.fromStream(await http_.send(request));
  } on Exception catch (e) {
    throw ApiException.network(e.toString());
  } finally {
    if (client == null) http_.close();
  }

  final bytes = decodeContent(response.headers['content-encoding'], response.bodyBytes);
  final decoded = decodeBody(response.headers['content-type'], bytes);
  if (response.statusCode >= 400) {
    throw ApiException.fromBody(response.statusCode, decoded);
  }
  return ApiResponse(response.statusCode, decoded);
}

/// Body según su `content-type`; vacío → `null`. Si no es JSON válido se
/// devuelve el texto tal cual.
Object? decodeBody(String? contentType, Uint8List bytes) {
  if (bytes.isEmpty) return null;
  final mime = contentType?.split(';').first.trim().toLowerCase();
  try {
    return switch (mime) {
      _json => jsonDecode(utf8.decode(bytes)),
      _ => utf8.decode(bytes, allowMalformed: true),
    };
  } on FormatException {
    return utf8.decode(bytes, allowMalformed: true);
  }
}
