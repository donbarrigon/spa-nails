import 'dart:typed_data';

import 'content_encoding_web.dart' if (dart.library.io) 'content_encoding_io.dart' as platform;

/// Deshace el `Content-Encoding` (gzip o deflate) de un body si sigue comprimido.
///
/// El header no basta para saberlo: el navegador y el `HttpClient` de
/// `dart:io` ya descomprimen solos y dejan el header como estaba. Por eso se
/// miran los primeros bytes, y un body que ya llegó descomprimido se devuelve
/// tal cual.
Uint8List decodeContent(String? contentEncoding, Uint8List bytes) {
  if (contentEncoding == null || bytes.isEmpty) return bytes;
  var out = bytes;
  // Varias codificaciones se aplican en el orden del header: se deshacen al revés.
  for (final coding in contentEncoding.split(',').reversed) {
    out = platform.decode(coding.trim().toLowerCase(), out);
  }
  return out;
}
