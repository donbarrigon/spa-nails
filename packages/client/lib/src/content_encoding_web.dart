import 'dart:typed_data';

/// Navegador: `fetch` entrega el body ya descomprimido, sea cual sea el
/// `Content-Encoding`.
Uint8List decode(String coding, Uint8List bytes) => bytes;
