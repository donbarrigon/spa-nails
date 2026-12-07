import 'dart:convert';

import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:spa_nails_mobile/core/deps.dart';
import 'package:spa_nails_mobile/core/google_auth.dart';
import 'package:spa_nails_mobile/core/session_storage.dart';
import 'package:spa_nails_mobile/core/theme/app_theme.dart';
import 'package:shared/shared.dart';
import 'package:spa_nails_mobile/features/catalog/card_colors.dart';
import 'package:spa_nails_mobile/features/catalog/service_card_tile.dart';
import 'package:spa_nails_mobile/features/catalog/services_page.dart';

Map<String, Object?> _card(String id, String name, String category, {bool featured = false}) => {
  'id': id,
  'name': name,
  'short_description': 'Descripción de $name',
  'price': 45000,
  'duration_min': 90,
  'category': category,
  'card': {'image': null, 'background': 'rose', 'badge': 'new', 'featured': featured},
  'has_extras': true,
};

final _cards = [_card('1', 'Manicure rusa', 'Manos', featured: true), _card('2', 'Pedicure spa', 'Pies')];

final _detail = {
  ..._card('1', 'Manicure rusa', 'Manos'),
  'sections': [
    {
      'type': 'process',
      'title': 'Así lo hacemos',
      'steps': ['Limado', 'Esmaltado'],
    },
    {'type': 'extras', 'title': 'Agrégale'},
    {
      'type': 'recommended',
      'title': 'También te gusta',
      'service_ids': ['2'],
    },
  ],
  'extras': [
    {'extra_id': '7', 'name': 'Piedras', 'description': '', 'price': 6000, 'duration_min': 15},
  ],
  'recommended': [_card('2', 'Pedicure spa', 'Pies')],
};

/// Las URLs que pidió la pantalla, con su query.
final _requests = <Uri>[];

Future<void> _pump(WidgetTester tester, {Size size = const Size(400, 900), ThemeData? theme}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  _requests.clear();

  final api = ApiClient(
    baseUrl: Uri.parse('https://api.test'),
    httpClient: MockClient((r) async {
      _requests.add(r.url);
      final body = switch (r.url.path) {
        '/api/catalog/services' => switch (r.url.queryParameters) {
          {'category': final category} => _cards.where((c) => c['category'] == category).toList(),
          {'q': final q} => _cards.where((c) => (c['name']! as String).toLowerCase().contains(q)).toList(),
          _ => _cards,
        },
        '/api/catalog/services/1' => _detail,
        _ => null,
      };
      return body == null
          ? http.Response('', 404)
          : http.Response.bytes(utf8.encode(jsonEncode(body)), 200, headers: {'content-type': 'application/json'});
    }),
  );

  await tester.pumpWidget(
    AppDeps(
      api: api,
      userApi: UserApi(api),
      profileApi: ProfileApi(api),
      catalogApi: CatalogApi(api),
      catalogAdminApi: CatalogAdminApi(api),
      trashApi: TrashApi(api),
      bookingApi: BookingApi(api),
      agendaAdminApi: AgendaAdminApi(api),
      google: GoogleAuth(),
      sessionStorage: SessionStorage(),
      child: MaterialApp(theme: theme ?? AppTheme.light, home: const ServicesPage()),
    ),
  );
  await _settle(tester);
}

/// Deja responder al cliente HTTP falso y dibuja el resultado.
Future<void> _settle(WidgetTester tester) async {
  await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('muestra las tarjetas y los chips de categoría', (tester) async {
    await _pump(tester);

    expect(find.text('Manicure rusa'), findsOneWidget);
    expect(find.text('Pedicure spa'), findsOneWidget);
    expect(find.text(r'$45.000'), findsNWidgets(2));
    expect(find.text('Nuevo'), findsNWidgets(2));
    expect(find.widgetWithText(ChoiceChip, 'Todas'), findsOneWidget);
    expect(find.widgetWithText(ChoiceChip, 'Manos'), findsOneWidget);
    expect(find.widgetWithText(ChoiceChip, 'Pies'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('en escritorio son dos columnas con el ancho de las demás pantallas', (tester) async {
    await _pump(tester, size: const Size(1280, 900));

    // El ancho de PageBody (720): la destacada ocupa la fila; las demás, media.
    expect(tester.getSize(find.byType(ServiceCardTile).first).width, 720);
    expect(tester.getSize(find.byType(ServiceCardTile).last).width, (720 - 16) / 2);
    expect(tester.takeException(), isNull);
  });

  testWidgets('en celular es una sola columna', (tester) async {
    await _pump(tester);

    expect(tester.getSize(find.byType(ServiceCardTile).last).width, 400 - 32);
  });

  testWidgets('el chip de categoría filtra en el backend', (tester) async {
    await _pump(tester);

    await tester.tap(find.widgetWithText(ChoiceChip, 'Pies'));
    await _settle(tester);

    expect(_requests.last.queryParameters, {'category': 'Pies'});
    expect(find.text('Manicure rusa'), findsNothing);
    expect(find.text('Pedicure spa'), findsOneWidget);
    // Los chips siguen siendo los de todo el catálogo.
    expect(find.widgetWithText(ChoiceChip, 'Manos'), findsOneWidget);
  });

  testWidgets('la búsqueda sin resultados lo dice', (tester) async {
    await _pump(tester);

    await tester.enterText(find.byType(SearchBar), 'uñas acrílicas');
    await tester.pump(const Duration(milliseconds: 400));
    await _settle(tester);

    expect(_requests.last.queryParameters, {'q': 'uñas acrílicas'});
    expect(find.text('No encontramos servicios con esa búsqueda.'), findsOneWidget);
  });

  testWidgets('la tarjeta abre el detalle con sus extras y recomendados', (tester) async {
    await _pump(tester);

    await tester.tap(find.text('Manicure rusa'));
    await _settle(tester);

    expect(find.text('Así lo hacemos'), findsOneWidget);
    expect(find.text('1. Limado'), findsOneWidget);
    expect(find.text('Piedras'), findsOneWidget);
    final recommended = find.text('Pedicure spa');
    await tester.scrollUntilVisible(recommended, 300, scrollable: find.byType(Scrollable).last);
    expect(recommended, findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('en modo oscuro los recomendados usan el texto de su paleta', (tester) async {
    await _pump(tester, theme: AppTheme.dark);

    await tester.tap(find.text('Manicure rusa'));
    await _settle(tester);
    final recommended = find.text('Pedicure spa');
    await tester.scrollUntilVisible(recommended, 300, scrollable: find.byType(Scrollable).last);

    expect(tester.widget<Text>(recommended).style?.color, cardColors(CardBackground.rose).$2);
  });
}
