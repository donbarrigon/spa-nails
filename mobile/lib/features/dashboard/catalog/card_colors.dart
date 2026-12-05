import 'package:flutter/painting.dart';
import 'package:shared/shared.dart';

/// Fondo y color de texto de cada fondo de la paleta, iguales a los de la web
/// (`service_card.css`).
(Color background, Color ink) cardColors(CardBackground background) => switch (background) {
  CardBackground.rose => (const Color(0xFFFFD9E8), const Color(0xFF5E0B3A)),
  CardBackground.nude => (const Color(0xFFF3DFD2), const Color(0xFF4A2A1C)),
  CardBackground.lilac => (const Color(0xFFE7DCF7), const Color(0xFF34205A)),
  CardBackground.mint => (const Color(0xFFD4F0E4), const Color(0xFF14432F)),
  CardBackground.gold => (const Color(0xFFF6E6B8), const Color(0xFF4A3600)),
};
