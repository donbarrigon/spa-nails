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
import 'package:spa_nails_mobile/features/accounts/my_accounts_page.dart';
import 'package:spa_nails_mobile/features/auth/session/session_bloc.dart';
import 'package:spa_nails_mobile/features/dashboard/accounts/accounts_page.dart';

SessionUser _user({List<String> permissions = const []}) => SessionUser(
  id: '1',
  nickname: 'ana',
  name: 'Ana Pérez',
  avatar: '',
  email: 'ana@correo.com',
  phone: '',
  roles: const ['customer'],
  permissions: permissions,
  createdAt: DateTime.utc(2026),
  updatedAt: DateTime.utc(2026),
);

Map<String, Object?> _account({int paid = 0, String? code}) {
  final discount = code == null ? 0 : 5000;
  final total = 51000 - discount;
  return {
    'id': '4',
    'appointment_id': '9',
    'user_id': '1',
    'customer_name': 'Ana Pérez',
    'show_names': true,
    'status': paid >= total ? 'paid' : 'pending',
    'total': total,
    'paid': paid,
    'credited': 0,
    'due': total - paid,
    'appointment_starts_at': '2026-12-10T15:00:00Z',
    'created_at': '2026-12-10T16:00:00Z',
    'discount_code': code,
    'online_enabled': true,
    'lines': [
      {
        'id': '1',
        'kind': 'service',
        'description': 'Manicure rusa',
        'unit_price': 45000,
        'auto': true,
        'person_name': 'Ana',
      },
      {'id': '2', 'kind': 'extra', 'description': 'Piedras', 'unit_price': 6000, 'auto': true, 'person_name': 'Ana'},
      if (code != null)
        {'id': '3', 'kind': 'discount', 'description': 'Código $code', 'unit_price': -discount, 'auto': true},
    ],
    'payments': [
      if (paid > 0)
        {'id': '1', 'method': 'cash', 'amount': paid, 'status': 'approved', 'created_at': '2026-12-10T16:00:00Z'},
    ],
  };
}

/// Una venta en el local de Ana: una lima pagada con tarjeta (con la imagen
/// del pago) y [limas] por cobrar.
Map<String, Object?> _sale({int limas = 0}) => {
  'id': '5',
  'appointment_id': null,
  'user_id': '1',
  'customer_name': 'Ana Pérez',
  'show_names': false,
  'status': 'pending',
  'total': 8000 * (1 + limas),
  'tax': 0,
  'paid': 8000,
  'credited': 0,
  'due': 8000 * limas,
  'appointment_starts_at': null,
  'created_at': '2026-12-11T15:00:00Z',
  'online_enabled': false,
  'lines': [
    {'id': '7', 'kind': 'product', 'description': 'Lima', 'unit_price': 8000, 'quantity': 1 + limas, 'variant_id': '3'},
  ],
  'payments': [
    {
      'id': '6',
      'method': 'card',
      'amount': 8000,
      'status': 'approved',
      'created_at': '2026-12-11T15:00:00Z',
      'receipt': {'path': 'payments/x.png', 'name': 'pago.png', 'mime': 'image/png', 'size': 10},
    },
  ],
};

/// La venta 5 anulada (la lima ya había salido) o pagada en línea con una
/// lima que faltó.
Map<String, Object?> _voided({String review = 'pending'}) => {
  ..._sale(),
  'id': '8',
  'status': 'void',
  'due': 0,
  'void_reason': 'Se equivocó',
  'pending_returns': review == 'pending' ? 1 : 0,
  'lines': [
    {
      'id': '9',
      'kind': 'product',
      'description': 'Lima',
      'unit_price': 8000,
      'quantity': 1,
      'variant_id': '3',
      'stock_out': 1,
      'return_status': review,
    },
  ],
};

Map<String, Object?> _missing({bool taken = false}) => {
  ..._sale(limas: 1),
  'id': '10',
  'status': 'paid',
  'due': 0,
  'paid': 16000,
  'missing_stock': !taken,
  'lines': [
    {
      'id': '11',
      'kind': 'product',
      'description': 'Lima',
      'unit_price': 8000,
      'quantity': 2,
      'variant_id': '3',
      'stock_out': taken ? 2 : 1,
    },
  ],
};

const _lima = {
  'id': '2',
  'name': 'Lima',
  'category': 'Limas',
  'for_sale': true,
  'variants': [
    {'id': '3', 'name': '', 'barcode': '880100', 'price': 8000, 'stock_store': 4},
  ],
};

Future<List<(String, String, Object?)>> _pump(WidgetTester tester, Widget page, {SessionUser? user}) async {
  final calls = <(String, String, Object?)>[];
  var current = _account();
  var sale = _sale();
  var voided = _voided();
  var missing = _missing();
  final api = ApiClient(
    baseUrl: Uri.parse('https://spa.test'),
    httpClient: MockClient((request) async {
      final body = request.body.isEmpty ? null : jsonDecode(request.body);
      calls.add((request.method, request.url.path, body));
      if (request.url.path == '/api/csrf-cookie') return http.Response('', 204);
      final (status, response) = switch ((request.method, request.url.path)) {
        ('GET', '/api/accounts') => (200, [current, sale]),
        ('GET', '/api/accounts/5') => (200, sale),
        ('GET', '/api/admin/accounts/5') => (200, sale),
        ('GET', '/api/admin/sale-products') => (200, [_lima]),
        ('GET', '/api/admin/accounts/8') => (200, voided),
        ('PUT', '/api/admin/account-lines/9/return') => (200, voided = _voided(review: 'returned')),
        ('GET', '/api/admin/accounts/10') => (200, missing),
        ('POST', '/api/admin/accounts/10/stock') => (200, missing = _missing(taken: true)),
        ('POST', '/api/admin/accounts/5/products') => (200, sale = _sale(limas: 2)),
        ('GET', '/api/accounts/4') => (200, current),
        ('GET', '/api/balance') => (200, {'balance': 0, 'movements': <Object?>[]}),
        ('POST', '/api/accounts/4/discount-code') when (body! as Map)['code'] == 'MAL' => (
          422,
          {
            'message': 'Datos inválidos',
            'errors': {
              'code': ['Este código no existe.'],
            },
          },
        ),
        ('POST', '/api/accounts/4/discount-code') => (200, current = _account(code: 'HOLA')),
        ('GET', '/api/admin/accounts') => (200, [current]),
        ('GET', '/api/admin/accounts/4') => (200, current),
        ('POST', '/api/admin/accounts/4/payments') => (200, current = _account(paid: 51000)),
        _ => (404, null),
      };
      return http.Response.bytes(
        utf8.encode(response == null ? '' : jsonEncode(response)),
        status,
        headers: {'content-type': 'application/json'},
      );
    }),
  );
  final session = SessionBloc(api: api, userApi: UserApi(api), storage: SessionStorage(), google: GoogleAuth())
    ..add(SessionStarted(user ?? _user(), remember: false));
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
  await _settle(tester);
  return calls;
}

Future<void> _settle(WidgetTester tester) async {
  await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('el cliente ve su cuenta y usa un código; si no sirve, ve por qué', (tester) async {
    final calls = await _pump(tester, const MyAccountsPage());
    expect(find.textContaining('falta \$51.000'), findsOneWidget);

    await tester.tap(find.text('Cita del Jueves 10 de diciembre'));
    await _settle(tester);
    expect(find.text('Manicure rusa'), findsOneWidget);
    expect(find.text('Pagar en línea'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'MAL');
    await tester.tap(find.text('Aplicar'));
    await _settle(tester);
    expect(find.text('Este código no existe.'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'HOLA');
    await tester.tap(find.text('Aplicar'));
    await _settle(tester);
    expect(find.text('Código HOLA'), findsWidgets);
    expect(calls.where((c) => c.$2 == '/api/accounts/4/discount-code'), hasLength(2));
  });

  testWidgets('la manicurista cobra en efectivo lo que falta', (tester) async {
    final calls = await _pump(tester, const StaffAccountPage(accountId: '4'));
    expect(find.text('Cargo o descuento'), findsNothing);

    await tester.tap(find.text('Cobrar'));
    await tester.pumpAndSettle();
    expect(find.text('51000'), findsOneWidget);
    await tester.tap(find.text('Cobrar').last);
    await _settle(tester);

    expect(calls.any((c) => c.$1 == 'POST' && c.$2 == '/api/admin/accounts/4/payments'), isTrue);
    final payment = calls.firstWhere((c) => c.$2 == '/api/admin/accounts/4/payments').$3! as Map;
    expect(payment, {'method': 'cash', 'amount': 51000});
    expect(find.text('Pagada'), findsOneWidget);
    expect(find.text('Cobrar'), findsNothing);
  });

  testWidgets('la transferencia no se cobra sin la imagen del pago', (tester) async {
    final calls = await _pump(tester, const StaffAccountPage(accountId: '4'));

    await tester.tap(find.text('Cobrar'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Transferencia'));
    await tester.pumpAndSettle();
    expect(find.text('Elegir imagen'), findsOneWidget);
    await tester.tap(find.text('Cobrar').last);
    await tester.pumpAndSettle();

    expect(find.text('Toma o elige la imagen del pago.'), findsOneWidget);
    expect(calls.where((c) => c.$2 == '/api/admin/accounts/4/payments'), isEmpty);
  });

  testWidgets('quien vende busca el producto y lo agrega a la venta', (tester) async {
    final calls = await _pump(
      tester,
      const StaffAccountPage(accountId: '5'),
      user: _user(permissions: const ['accounts.create']),
    );
    expect(find.text('Compra en el local del Viernes 11 de diciembre'), findsOneWidget);
    expect(find.byTooltip('Ver la imagen del pago'), findsOneWidget);

    await tester.enterText(find.widgetWithText(TextField, 'Agregar producto'), 'lima');
    await tester.pumpAndSettle();
    expect(find.text('\$8.000 · 4 en tienda'), findsOneWidget);
    await tester.tap(find.text('\$8.000 · 4 en tienda'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Cantidad'), '2');
    await tester.tap(find.text('Guardar'));
    await _settle(tester);

    final sold = calls.firstWhere((c) => c.$1 == 'POST' && c.$2 == '/api/admin/accounts/5/products').$3! as Map;
    expect(sold, {'variant_id': '3', 'quantity': 2});
    expect(find.text('3 × \$8.000'), findsOneWidget);
    expect(find.text('Cobrar'), findsOneWidget);
  });

  testWidgets('el encargado revisa si lo de una cuenta anulada volvió a la tienda', (tester) async {
    final calls = await _pump(
      tester,
      const StaffAccountPage(accountId: '8'),
      user: _user(permissions: const ['accounts.update']),
    );
    expect(find.text('Productos de la cuenta anulada'), findsOneWidget);
    expect(find.text('Por revisar'), findsOneWidget);
    await tester.tap(find.text('Volvió'));
    await _settle(tester);

    final review = calls.firstWhere((c) => c.$1 == 'PUT' && c.$2 == '/api/admin/account-lines/9/return').$3! as Map;
    expect(review, {'returned': true});
    expect(find.text('Volvió a la tienda'), findsOneWidget);
    expect(find.text('No volvió'), findsNothing);
  });

  testWidgets('si faltó producto al pagar en línea, el encargado lo saca cuando llega', (tester) async {
    final calls = await _pump(
      tester,
      const StaffAccountPage(accountId: '10'),
      user: _user(permissions: const ['accounts.update']),
    );
    expect(find.text('Falta producto'), findsOneWidget);
    expect(find.textContaining('1 × Lima'), findsOneWidget);
    await tester.tap(find.text('Sacar de la tienda'));
    await _settle(tester);

    expect(calls.any((c) => c.$1 == 'POST' && c.$2 == '/api/admin/accounts/10/stock'), isTrue);
    expect(find.text('Falta producto'), findsNothing);
  });

  testWidgets('el cliente ve su compra en el local', (tester) async {
    await _pump(tester, const MyAccountsPage());

    await tester.tap(find.text('Compra en el local del Viernes 11 de diciembre'));
    await _settle(tester);
    expect(find.text('Lima'), findsOneWidget);
    expect(find.textContaining('Tarjeta'), findsOneWidget);
    expect(find.byTooltip('Ver la imagen del pago'), findsOneWidget);
  });
}
