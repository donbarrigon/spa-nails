import 'package:flutter/widgets.dart';
import 'package:shared/shared.dart';

import '../../core/api.dart';

/// Fondo y color de texto de cada fondo de la paleta, iguales a los de la web
/// (`service_card.css`).
(Color background, Color ink) cardColors(CardBackground background) => switch (background) {
  CardBackground.rose => (const Color(0xFFFFD9E8), const Color(0xFF5E0B3A)),
  CardBackground.nude => (const Color(0xFFF3DFD2), const Color(0xFF4A2A1C)),
  CardBackground.lilac => (const Color(0xFFE7DCF7), const Color(0xFF34205A)),
  CardBackground.mint => (const Color(0xFFD4F0E4), const Color(0xFF14432F)),
  CardBackground.gold => (const Color(0xFFF6E6B8), const Color(0xFF4A3600)),
};

/// URL de una imagen del catálogo (ruta en el disco público); `null` sin imagen.
String? catalogImageUrl(String? path) => path == null || path.isEmpty ? null : backendUrl('/storage/$path');

/// Banner con imagen: la imagen y un degradado oscuro encima, para que el
/// texto claro de [child] se lea, como en la web.
class ImageBanner extends StatelessWidget {
  const ImageBanner({super.key, required this.url, required this.child, this.borderRadius, this.padding});

  final String url;
  final Widget child;
  final BorderRadius? borderRadius;
  final EdgeInsets? padding;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: BoxDecoration(
      borderRadius: borderRadius,
      color: const Color(0xFF202020),
      image: DecorationImage(image: NetworkImage(url), fit: BoxFit.cover),
    ),
    child: DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: borderRadius,
        gradient: const LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [Color(0x1A000000), Color(0xB3000000)],
        ),
      ),
      child: Padding(padding: padding ?? EdgeInsets.zero, child: child),
    ),
  );
}
