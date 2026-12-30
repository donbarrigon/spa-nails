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
import 'package:spa_nails_mobile/features/dashboard/catalog/editor_commands.dart';
import 'package:spa_nails_mobile/features/dashboard/catalog/service_editor_page.dart';
import 'package:spa_nails_mobile/features/dashboard/inventory/inventory_page.dart';
import 'package:spa_nails_mobile/features/dashboard/products/products_page.dart';
import 'package:spa_nails_mobile/features/dashboard/purchases/purchases_page.dart';
import 'package:spa_nails_mobile/features/dashboard/supplies/supplies_page.dart';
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

/// Una compra abierta del admin, con el esmalte rojo si [quantity] > 0.
Map<String, Object?> _purchase({int quantity = 0}) => {
  'id': '8',
  'supplier_id': '3',
  'supplier_name': 'Distribuidora Bella',
  'purchase_order_id': null,
  'invoice_number': 'FE100',
  'invoice_total': 50000,
  'status': 'open',
  'holder_id': '1',
  'holder_name': 'Administrador',
  'total': quantity * 5000,
  'lines': [
    if (quantity > 0)
      {
        'id': '20',
        'variant_id': '5',
        'description': 'Masglo Esmalte clásico · Rojo',
        'quantity': quantity,
        'unit_cost': 5000,
        'last_cost': 5000,
      },
  ],
};

/// Un pedido interno de Ana: 3 acetonas, con [status].
Map<String, Object?> _internalOrder(String status, {int quantity = 0}) => {
  'id': '4',
  'requested_by': '2',
  'requester_name': 'Ana',
  'status': status,
  'cost': quantity * 5000,
  'lines': [
    {'variant_id': '7', 'description': 'Acetona galón', 'requested': 3, 'quantity': quantity, 'stock_store': 2},
  ],
  'created_at': '2026-12-20T10:00:00Z',
};

Map<String, Object?> _container(String id, {String? finishedAt}) => {
  'id': id,
  'variant_id': '7',
  'description': 'Acetona galón',
  'user_id': null,
  'opened_by': '2',
  'opened_at': '2026-12-01T10:00:00Z',
  'finished_at': finishedAt,
  'services': 5,
  'expected_services': 25,
  'low_yield': finishedAt != null,
};

final _routes = <String, Object?>{
  // Los POST piden antes la cookie XSRF-TOKEN.
  '/api/csrf-cookie': <String, Object?>{},
  '/api/admin/catalog/services': [
    _service,
    {
      ..._service,
      'id': '2',
      'draft': {...(_service['draft']! as Map<String, Object?>), 'name': 'Pedicure', 'sections': <Object?>[]},
    },
  ],
  '/api/admin/catalog/services/1/publication': {
    ..._service,
    'published': _service['draft'],
    'published_at': '2026-12-06T10:00:00Z',
    'has_unpublished_changes': false,
  },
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
  '/api/admin/products': [
    {
      'id': '1',
      'name': 'Esmalte clásico',
      'brand': 'Masglo',
      'category': 'Esmaltes',
      'for_sale': true,
      'internal_use': true,
      'images': <Object?>[],
      'variants': [
        {
          'id': '5',
          'name': 'Rojo',
          'barcode': '770100',
          'price': 9000,
          'stock_store': 2,
          'min_store': 3,
          'last_cost': 5000,
        },
        {'id': '6', 'name': 'Azul', 'barcode': null, 'price': 12000},
      ],
      'published_at': '2026-12-20T10:00:00Z',
    },
    {
      'id': '2',
      'name': 'Acetona galón',
      'category': 'Removedores',
      'for_sale': false,
      'internal_use': true,
      'variants': [
        {'id': '7', 'name': '', 'barcode': null, 'price': 0},
      ],
    },
  ],
  '/api/admin/suppliers': [
    {'id': '3', 'name': 'Distribuidora Bella'},
  ],
  '/api/admin/purchase-orders': <Object?>[],
  '/api/admin/purchases': [_purchase()],
  '/api/admin/purchases/8/lines': _purchase(quantity: 3),
  '/api/admin/internal-orders': [_internalOrder('requested')],
  '/api/admin/internal-orders/4/decision': _internalOrder('approved', quantity: 2),
  '/api/admin/internal-orders/4/delivery': {
    ..._internalOrder('delivered', quantity: 2),
    'delivered_at': '2026-12-20T11:00:00Z',
  },
  '/api/admin/containers': [_container('1'), _container('2', finishedAt: '2026-12-13T10:00:00Z')],
  '/api/admin/supplies': {
    'products': [
      {
        'id': '2',
        'name': 'Acetona galón',
        'category': 'Removedores',
        'internal_use': true,
        'variants': [
          {'id': '7', 'name': '', 'barcode': '770900', 'stock_store': 2, 'stock_spa': 3},
        ],
      },
      {
        'id': '3',
        'name': 'Limas',
        'category': 'Limas',
        'internal_use': true,
        'variants': [
          {'id': '8', 'name': '', 'stock_spa': 0},
        ],
      },
    ],
    'staff': [
      {'id': '2', 'name': 'Ana'},
    ],
  },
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

Future<void> _pump(WidgetTester tester, Widget page, {Size size = const Size(400, 900)}) async {
  tester.view.physicalSize = size;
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
      catalogApi: CatalogApi(api),
      catalogAdminApi: CatalogAdminApi(api),
      trashApi: TrashApi(api),
      bookingApi: BookingApi(api),
      agendaAdminApi: AgendaAdminApi(api),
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

  testWidgets('desde la lista se publica el borrador', (tester) async {
    await _pump(tester, const CatalogPage());

    expect(find.byTooltip('Publicar el borrador'), findsNWidgets(2));
    await tester.tap(find.byTooltip('Publicar el borrador').first);
    await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await tester.pumpAndSettle();

    expect(find.text('Publicado'), findsOneWidget);
    expect(find.byTooltip('Publicar el borrador'), findsOneWidget);
  });

  testWidgets('el editor dibuja todas las secciones del borrador', (tester) async {
    await _pump(tester, const ServiceEditorPage(serviceId: '1'));

    expect(find.text('Editar servicio'), findsOneWidget);
    for (final type in SectionType.editable) {
      await tester.scrollUntilVisible(find.text(type.label.toUpperCase()), 300, scrollable: _page);
      expect(find.text(type.label.toUpperCase()), findsOneWidget);
    }
    await tester.scrollUntilVisible(find.text('Apariencia'), -300, scrollable: _page);
    expect(find.text('Banner'), findsOneWidget);
    expect(find.text('Fondo de la página'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('en celular las acciones del editor van en la barra inferior', (tester) async {
    await _pump(tester, const ServiceEditorPage(serviceId: '1'));

    final bar = find.byType(EditorCommandBar);
    expect(bar, findsOneWidget);
    for (final label in ['Vista previa', 'Guardar', 'Publicar', 'Más']) {
      expect(find.descendant(of: bar, matching: find.text(label)), findsOneWidget);
    }
    expect(find.byType(EditorCommandPanel), findsNothing);

    await tester.tap(find.byTooltip('Más acciones'));
    await tester.pumpAndSettle();
    expect(find.text('Eliminar'), findsOneWidget);
  });

  testWidgets('en escritorio las acciones del editor van en el panel derecho', (tester) async {
    await _pump(tester, const ServiceEditorPage(serviceId: '1'), size: const Size(1280, 900));

    final panel = find.byType(EditorCommandPanel);
    expect(panel, findsOneWidget);
    for (final label in ['Guardar y publicar', 'Guardar borrador', 'Vista previa del borrador', 'Eliminar']) {
      expect(find.descendant(of: panel, matching: find.text(label)), findsOneWidget);
    }
    expect(find.byType(EditorCommandBar), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('descartar cambios vuelve al último borrador guardado', (tester) async {
    await _pump(tester, const ServiceEditorPage(serviceId: '1'));

    Future<void> discard() async {
      await tester.tap(find.byTooltip('Más acciones'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Descartar cambios'));
      await tester.pumpAndSettle();
    }

    await discard();
    expect(find.text('No hay cambios sin guardar.'), findsOneWidget);

    await tester.enterText(find.widgetWithText(TextField, 'Nombre'), 'Otro nombre');
    await discard();
    await tester.tap(find.text('Descartar'));
    await tester.pumpAndSettle();

    expect(find.text('Manicure rusa'), findsOneWidget);
    expect(find.text('Otro nombre'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('el banner con imagen deja subir una', (tester) async {
    await _pump(tester, const ServiceEditorPage(serviceId: '1'));

    await tester.scrollUntilVisible(find.text('Banner'), 300, scrollable: _page);
    await tester.ensureVisible(find.text('Imagen').first);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Imagen').first);
    await tester.pumpAndSettle();

    expect(find.text('Subir imagen'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('los productos se buscan por código y se filtran', (tester) async {
    await _pump(tester, const ProductsPage());

    expect(find.textContaining(r'$9.000 a $12.000 · 2 variantes'), findsOneWidget);
    await tester.enterText(find.byType(TextField), '770100');
    await tester.pumpAndSettle();
    expect(find.text('Esmalte clásico'), findsOneWidget);
    expect(find.text('Acetona galón'), findsNothing);

    await tester.enterText(find.byType(TextField), '');
    await tester.tap(find.text('Sin publicar'));
    await tester.pumpAndSettle();
    expect(find.text('Ningún producto coincide.'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('el editor avisa de un producto parecido y agrega y quita variantes', (tester) async {
    await _pump(tester, const ProductsPage());
    await tester.tap(find.text('Nuevo producto'));
    await tester.pumpAndSettle();

    await tester.enterText(find.widgetWithText(TextField, 'Nombre'), 'esmalte clasico');
    await tester.pumpAndSettle();
    expect(find.textContaining('Ya existe algo parecido: Esmalte clásico'), findsOneWidget);

    await tester.enterText(find.widgetWithText(TextField, 'Marca'), 'mas');
    await tester.pumpAndSettle();
    await tester.tap(find.text('Masglo'));
    await tester.pumpAndSettle();
    expect(find.widgetWithText(TextField, 'Masglo'), findsOneWidget);

    await tester.scrollUntilVisible(find.text('Agregar variante'), 200, scrollable: _page);
    await tester.tap(find.text('Agregar variante'));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(find.text('Agregar variante'), 200, scrollable: _page);
    await tester.tap(find.byTooltip('Quitar variante').last);
    await tester.pumpAndSettle();
    expect(find.byTooltip('Quitar variante'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('el ingreso abierto se continúa y el lector agrega con el último costo', (tester) async {
    await _pump(tester, const PurchasesPage());
    expect(find.text('Ingresar una factura'), findsNothing);
    await tester.tap(find.textContaining('Continuar mi ingreso'));
    await tester.pumpAndSettle();
    expect(find.text('Todavía no has agregado productos.'), findsOneWidget);

    // Un lector USB escribe el código y Enter.
    await tester.enterText(find.widgetWithText(TextField, 'Agregar producto'), '770100');
    await tester.testTextInput.receiveAction(TextInputAction.search);
    await tester.pumpAndSettle();
    expect(find.widgetWithText(TextField, '5000'), findsOneWidget);
    await tester.enterText(find.widgetWithText(TextField, 'Cantidad'), '3');
    await tester.tap(find.text('Guardar'));
    await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await tester.pumpAndSettle();

    await tester.scrollUntilVisible(find.text('Terminar ingreso'), 200, scrollable: _page);
    expect(find.textContaining(r'3 × $5.000 = $15.000'), findsOneWidget);
    await tester.tap(find.text('Terminar ingreso'));
    await tester.pumpAndSettle();
    expect(find.textContaining(r'Los productos suman $15.000 y la factura dice $50.000.'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('el inventario marca lo que está por acabarse', (tester) async {
    await _pump(tester, const InventoryPage());
    expect(find.text('Acetona galón'), findsOneWidget);
    await tester.tap(find.text('Por acabarse (1)'));
    await tester.pumpAndSettle();
    expect(find.text('Masglo Esmalte clásico · Rojo'), findsOneWidget);
    expect(find.text('Acetona galón'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('el encargado ajusta, aprueba y entrega un pedido interno', (tester) async {
    await _pump(tester, const SuppliesPage());
    await tester.tap(find.text('Pedido 4 · Ana'));
    await tester.pumpAndSettle();
    expect(find.text('No alcanza'), findsOneWidget);
    expect(find.text('Entregar'), findsNothing);

    await tester.tap(find.text('Acetona galón'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Cantidad'), '2');
    await tester.tap(find.text('Guardar'));
    await tester.pumpAndSettle();
    expect(find.text('No alcanza'), findsNothing);

    for (final action in ['Aprobar', 'Entregar']) {
      await tester.tap(find.text(action));
      await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
      await tester.pumpAndSettle();
    }
    expect(find.textContaining(r'Gasto: $10.000.'), findsOneWidget);
    expect(find.text('Devolver'), findsOneWidget);
    expect(find.text('Cancelar pedido'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('se piden insumos con el lector', (tester) async {
    await _pump(tester, const SuppliesPage());
    await tester.tap(find.text('Pedir insumos'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Agregar producto'), '770900');
    await tester.testTextInput.receiveAction(TextInputAction.search);
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Cantidad'), '2');
    await tester.tap(find.text('Guardar'));
    await tester.pumpAndSettle();
    expect(find.text('Pides 2 · hay 2 en la tienda'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('los envases muestran lo que rindieron y se empieza uno sin abrir', (tester) async {
    await _pump(tester, const SuppliesPage());
    await tester.tap(find.text('Envases'));
    await tester.pumpAndSettle();
    // En porcentaje: al abierto le queda el 80 %; el terminado rindió el 20 %.
    expect(find.textContaining('duró 12 días'), findsOneWidget);
    expect(find.textContaining('de 25 servicios'), findsNothing);
    expect(find.text('80 % · Casi lleno'), findsOneWidget);
    expect(find.text('Rindió 20 %'), findsOneWidget);
    expect(find.byType(LinearProgressIndicator), findsNWidgets(2));
    expect(find.text('Rindió poco'), findsOneWidget);
    expect(find.text('Terminar'), findsOneWidget);

    await tester.tap(find.text('Empezar un envase'));
    await tester.pumpAndSettle();
    // Tres en el spa, uno ya abierto; de limas no hay.
    expect(find.text('2 sin abrir'), findsOneWidget);
    expect(find.text('Limas'), findsNothing);
    await tester.tap(find.text('2 sin abrir'));
    await tester.pumpAndSettle();
    expect(find.text('Todo el spa'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('un producto de uso interno dice cuánto rinde y en qué servicios', (tester) async {
    await _pump(tester, const ProductsPage());
    await tester.enterText(find.byType(TextField), 'acetona');
    await tester.pumpAndSettle();
    await tester.tap(find.text('Acetona galón'));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(find.widgetWithText(FilterChip, 'Pedicure'), 200, scrollable: _page);
    await tester.ensureVisible(find.widgetWithText(FilterChip, 'Pedicure'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilterChip, 'Pedicure'));
    await tester.pumpAndSettle();
    expect(tester.widget<FilterChip>(find.widgetWithText(FilterChip, 'Pedicure')).selected, isTrue);
    expect(tester.takeException(), isNull);
  });

  testWidgets('la papelera deja recuperar y, al admin, borrar del todo', (tester) async {
    await _pump(tester, const TrashPage());

    expect(find.text('Figuritas'), findsOneWidget);
    expect(find.byTooltip('Recuperar Figuritas'), findsOneWidget);
    expect(find.byTooltip('Borrar del todo Figuritas'), findsOneWidget);
  });
}
