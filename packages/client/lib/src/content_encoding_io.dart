import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

/// Mobile y escritorio: descomprime con `dart:io` solo si los bytes siguen
/// comprimidos; si no se pueden leer, los deja como llegaron.
Uint8List decode(String coding, Uint8List bytes) => switch (coding) {
  'gzip' || 'x-gzip' when _isGzip(bytes) => _tryDecode(gzip, bytes),
  'deflate' when _isZlib(bytes) => _tryDecode(zlib, bytes),
  _ => bytes,
};

bool _isGzip(Uint8List b) => b.length >= 2 && b[0] == 0x1f && b[1] == 0x8b;

/// Cabecera zlib (RFC 1950): método 8 y los dos bytes múltiplo de 31.
bool _isZlib(Uint8List b) => b.length >= 2 && b[0] & 0x0f == 8 && ((b[0] << 8) | b[1]) % 31 == 0;

Uint8List _tryDecode(Codec<List<int>, List<int>> codec, Uint8List bytes) {
  try {
    final out = codec.decode(bytes);
    // Un gzip truncado no lanza error: devuelve vacío.
    return out.isEmpty ? bytes : Uint8List.fromList(out);
  } on FormatException {
    return bytes;
  }
}
