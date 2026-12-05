import 'dart:convert';

import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:shared/shared.dart';
import 'package:spa_nails_mobile/core/bloc/bloc_provider.dart';
import 'package:spa_nails_mobile/core/deps.dart';
import 'package:spa_nails_mobile/core/google_auth.dart';
import 'package:spa_nails_mobile/core/session_storage.dart';
import 'package:spa_nails_mobile/core/theme/app_theme.dart';
import 'package:spa_nails_mobile/features/auth/session/session_bloc.dart';
import 'package:spa_nails_mobile/features/dashboard/catalog/catalog_page.dart';
import 'package:spa_nails_mobile/features/dashboard/catalog/service_editor_page.dart';
import 'package:spa_nails_mobile/features/dashboard/trash/trash_page.dart';

final _admin = SessionUser(
  id: '1',
  nickname: 'admin',
  name: 'Administrador',
  avatar: '',
  email: 'admin@correo.com',
  phone: '+573000000002',
  roles: const ['admin'],
  createdAt: DateTime.utc(2026),
  updatedAt: DateTime.utc(2026),
);

final _service = {
  'id': '1',
  'draft': {
    'name': 'Manicure rusa',
    'short_description': 'Cutícula perfecta',
    'price': 45000,
    'duration_min': 90,
    'category': 'Manos',
    'card': {'image': null, 'background': 'lilac', 'badge': 'popular', 'featured': true},
    'extras': [
      {'extra_id': '7', 'price': 6000, 'duration_min': 15, 'active': true},
    ],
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
      {
        'type': 'includes',
        'included': ['Limado'],
        'excluded': ['Retiro'],
      },
      {'type': 'aftercare', 'text': 'Evita el agua caliente.', 'lasts_days': 21, 'touch_up_days': null},
      {
        'type': 'warnings',
        'items': ['No si hay hongos'],
      },
      {
        'type': 'faq',
        'items': [
          {'question': '¿Duele?', 'answer': 'No.'},
        ],
      },
      {'type': 'text', 'title': 'Nota', 'body': 'Hola **mundo**'},
    ],
    'active': true,
  },
  'published': null,
  'published_at': null,
  'position': 0,
  'has_unpublished_changes': true,
};

final _routes = <String, Object?>{
  '/api/admin/catalog/services': [
    _service,
    {
      ..._service,
      'id': '2',
      'draft': {...(_service['draft']! as Map<String, Object?>), 'name': 'Pedicure', 'sections': <Object?>[]},
    },
  ],
  '/api/admin/catalog/extras': [
    {
      'id': '7',
      'name': 'Piedras',
      'description': '',
      'category': 'Decoración',
      'suggested_price': 5000,
      'suggested_duration_min': 10,
      'active': true,
    },
  ],
  '/api/admin/trash': [
    {
      'id': '9',
      'entity': 'extras',
      'entity_id': '3',
      'name': 'Figuritas',
      'deleted_by': '1',
      'deleted_at': '2026-12-05T10:00:00Z',
      'can_force_delete': true,
    },
  ],
};

Future<void> _pump(WidgetTester tester, Widget page) async {
  tester.view.physicalSize = const Size(400, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);

  final api = ApiClient(
    baseUrl: Uri.parse('https://api.test'),
    httpClient: MockClient(
      (r) async => switch (_routes[r.url.path]) {
        final body? => http.Response.bytes(
          utf8.encode(jsonEncode(body)),
          200,
          headers: {'content-type': 'application/json'},
        ),
        _ => http.Response('', 404),
      },
    ),
  );
  final session = SessionBloc(api: api, userApi: UserApi(api), storage: SessionStorage(), google: GoogleAuth())
    ..add(SessionStarted(_admin, remember: false));
  // `SessionStarted` toca el almacén seguro (un canal de plataforma): fuera del reloj falso.
  await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));

  await tester.pumpWidget(
    AppDeps(
      api: api,
      userApi: UserApi(api),
      profileApi: ProfileApi(api),
      catalogApi: CatalogAdminApi(api),
      trashApi: TrashApi(api),
      google: GoogleAuth(),
      sessionStorage: SessionStorage(),
      child: BlocProvider<SessionBloc>(
        create: () => session,
        child: MaterialApp(theme: AppTheme.light, home: page),
      ),
    ),
  );
  await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
  await tester.pumpAndSettle();
}

/// El scroll de la página, no el de los campos de varias líneas.
final _page = find.byType(Scrollable).first;

void main() {
  testWidgets('la lista del catálogo muestra el estado de cada servicio', (tester) async {
    await _pump(tester, const CatalogPage());

    expect(find.text('Manicure rusa'), findsOneWidget);
    expect(find.text('Sin publicar'), findsNWidgets(2));
    expect(find.text('Nuevo servicio'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('el editor dibuja todas las secciones del borrador', (tester) async {
    await _pump(tester, const ServiceEditorPage(serviceId: '1'));

    expect(find.text('Editar servicio'), findsOneWidget);
    for (final type in SectionType.editable) {
      await tester.scrollUntilVisible(find.text(type.label.toUpperCase()), 300, scrollable: _page);
      expect(find.text(type.label.toUpperCase()), findsOneWidget);
    }
    await tester.scrollUntilVisible(find.text('Guardar borrador'), 300, scrollable: _page);
    expect(tester.takeException(), isNull);
  });

  testWidgets('la papelera deja recuperar y, al admin, borrar del todo', (tester) async {
    await _pump(tester, const TrashPage());

    expect(find.text('Figuritas'), findsOneWidget);
    expect(find.byTooltip('Recuperar Figuritas'), findsOneWidget);
    expect(find.byTooltip('Borrar del todo Figuritas'), findsOneWidget);
  });
}
