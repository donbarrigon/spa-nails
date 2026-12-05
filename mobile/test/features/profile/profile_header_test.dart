import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared/shared.dart';
import 'package:spa_nails_mobile/features/profile/overview/profile_header.dart';

final _user = SessionUser.fromJson(const {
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
});

void main() {
  // La foto cuelga bajo el fondo: si queda fuera de los límites del Stack,
  // Flutter dibuja el botón pero no le entrega los toques.
  for (final (tooltip, title) in [('Foto de perfil', 'Elegir foto'), ('Imagen de fondo', 'Elegir imagen de fondo')]) {
    testWidgets('el botón "$tooltip" abre su menú', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: ListView(children: [ProfileHeader(user: _user)]),
          ),
        ),
      );

      await tester.tap(find.byTooltip(tooltip));
      await tester.pumpAndSettle();

      expect(find.text(title), findsOneWidget);
    });
  }
}
