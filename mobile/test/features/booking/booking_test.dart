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
import 'package:spa_nails_mobile/features/appointments/my_appointments_page.dart';
import 'package:spa_nails_mobile/features/auth/session/session_bloc.dart';
import 'package:spa_nails_mobile/features/booking/booking_page.dart';
import 'package:spa_nails_mobile/features/dashboard/agenda/agenda_page.dart';

SessionUser _user({List<String> roles = const ['customer'], String id = '1'}) => SessionUser(
  id: id,
  nickname: 'ana',
  name: 'Ana Pérez',
  avatar: '',
  email: 'ana@correo.com',
  phone: '+573001234567',
  roles: roles,
  createdAt: DateTime.utc(2026),
  updatedAt: DateTime.utc(2026),
);

final _card = {
  'id': '1',
  'name': 'Manicure rusa',
  'short_description': 'Cutícula perfecta',
  'price': 45000,
  'duration_min': 60,
  'category': 'Manos',
  'card': {'image': null, 'background': 'rose', 'badge': null, 'featured': false},
  'has_extras': true,
};

final _detail = {
  ..._card,
  'sections': <Object?>[],
  'extras': [
    {'extra_id': '7', 'name': 'Piedras', 'description': '', 'price': 6000, 'duration_min': 15},
  ],
  'recommended': <Object?>[],
};

/// Mañana a las 10:00 en el local (15:00 UTC): siempre en el futuro.
final _start = () {
  final now = DateTime.now().toUtc();
  return DateTime.utc(now.year, now.month, now.day + 1, 15);
}();

Map<String, Object?> _item(String status) => {
  'id': '5',
  'person_name': 'Ana',
  'service_id': '1',
  'service_name': 'Manicure rusa',
  'service_price': 45000,
  'service_duration_min': 60,
  'extras': [
    {'extra_id': '7', 'name': 'Piedras', 'price': 6000, 'duration_min': 15},
  ],
  'employee_id': '3',
  'employee_name': 'Laura',
  'starts_at': _start.toIso8601String(),
  'ends_at': _start.add(const Duration(minutes: 75)).toIso8601String(),
  'status': status,
};

Map<String, Object?> _appointment(String status, {DateTime? changeUntil, List<Object?> requests = const []}) => {
  'id': '9',
  'user_id': '1',
  'customer_name': 'Ana Pérez',
  'customer_phone': '+573001234567',
  'source': 'customer',
  'notes': '',
  'starts_at': _start.toIso8601String(),
  'ends_at': _start.add(const Duration(minutes: 75)).toIso8601String(),
  'created_at': DateTime.now().toUtc().toIso8601String(),
  'items': [_item(status)],
  'total': 51000,
  'status': status,
  'confirm_by': null,
  'change_until': changeUntil?.toIso8601String(),
  'requests': requests,
};

/// Lo que responde la agenda del personal; cada test lo cambia si hace falta.
var _agenda = [_appointment('pending')];

/// Lo que pidió la pantalla: método, ruta y cuerpo.
final _requests = <(String, String, Object?)>[];

Future<void> _pump(WidgetTester tester, Widget page, {SessionUser? user, bool keepAgenda = false}) async {
  tester.view.physicalSize = const Size(400, 1400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  _requests.clear();
  if (!keepAgenda) _agenda = [_appointment('pending')];

  final api = ApiClient(
    baseUrl: Uri.parse('https://api.test'),
    httpClient: MockClient((r) async {
      final body = r.body.isEmpty ? null : jsonDecode(r.body);
      _requests.add((r.method, r.url.path, body));
      final (status, response) = switch ((r.method, r.url.path)) {
        (_, '/api/csrf-cookie') => (200, <String, Object?>{}),
        ('GET', '/api/catalog/services') => (200, [_card]),
        ('GET', '/api/catalog/services/1') => (200, _detail),
        ('GET', '/api/booking/manicurists') => (
          200,
          [
            {
              'id': '3',
              'name': 'Laura',
              'avatar': '',
              'service_ids': ['1'],
              'extra_ids': ['7'],
            },
          ],
        ),
        ('POST', '/api/booking/availability') => (
          200,
          {
            'date': formatIsoDate(_start),
            'closed': false,
            'closure': null,
            'slots': [
              {
                'starts_at': _start.toIso8601String(),
                'ends_at': _start.add(const Duration(minutes: 75)).toIso8601String(),
                'items': [
                  {
                    'employee_id': '3',
                    'employee_name': 'Laura',
                    'starts_at': _start.toIso8601String(),
                    'ends_at': _start.add(const Duration(minutes: 75)).toIso8601String(),
                  },
                ],
              },
            ],
          },
        ),
        ('POST', '/api/appointments') => (201, _appointment('pending')),
        ('GET', '/api/appointments') => (200, [_appointment('pending')]),
        ('GET', '/api/admin/appointments') => (200, _agenda),
        ('POST', '/api/appointments/9/cancellation') => (200, _appointment('cancelled')),
        ('PUT', '/api/admin/appointment-requests/3') => (200, _appointment('cancelled')),
        ('PUT', '/api/admin/appointment-items/5/closure') => (200, _appointment('completed')),
        ('PUT', '/api/admin/appointment-items/5/status') => (200, _appointment((body! as Map)['status'] as String)),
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
}

/// Deja responder al cliente HTTP falso y redibuja.
Future<void> _settle(WidgetTester tester) async {
  await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('el cliente elige extras, día y horario, y reserva', (tester) async {
    Appointment? booked;
    await _pump(
      tester,
      Builder(
        builder: (context) => TextButton(
          onPressed: () async => booked = await BookingPage.open(context, serviceId: '1', person: 'Ana'),
          child: const Text('abrir'),
        ),
      ),
    );
    await tester.tap(find.text('abrir'));
    await _settle(tester);

    expect(find.text('Manicure rusa'), findsWidgets);
    expect(find.text('Elige un día para ver los horarios.'), findsOneWidget);

    await tester.tap(find.text('Piedras +\$6.000'));
    await _settle(tester);
    expect(find.text('\$51.000'), findsOneWidget);

    await tester.tap(find.widgetWithText(TextField, 'Día'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OK'));
    await _settle(tester);

    final search = _requests.lastWhere((r) => r.$2 == '/api/booking/availability');
    expect((search.$3! as Map)['items'], [
      {
        'person_name': 'Ana',
        'service_id': '1',
        'extra_ids': ['7'],
        'employee_id': null,
      },
    ]);
    expect(find.text('10:00 a. m.'), findsOneWidget);

    await tester.tap(find.text('10:00 a. m.'));
    await tester.pumpAndSettle();
    expect(find.text('10:00 a. m. con Laura'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, 'Reservar'));
    await _settle(tester);

    expect(_requests.where((r) => r.$1 == 'POST' && r.$2 == '/api/appointments'), hasLength(1));
    expect(booked?.status, AppointmentStatus.pending);
    expect(find.text('abrir'), findsOneWidget);
  });

  testWidgets('sin horario elegido no reserva', (tester) async {
    await _pump(tester, const BookingPage(serviceId: '1', person: 'Ana'));

    await tester.tap(find.widgetWithText(FilledButton, 'Reservar'));
    await _settle(tester);

    expect(find.text('Elige uno de los horarios disponibles.'), findsOneWidget);
    expect(_requests.where((r) => r.$2 == '/api/appointments'), isEmpty);
  });

  testWidgets('Mis citas muestra las próximas con su estado', (tester) async {
    await _pump(tester, const MyAppointmentsPage());

    expect(find.text('Próximas'), findsOneWidget);
    expect(find.text('Pendiente de confirmar'), findsOneWidget);
    expect(find.text('Manicure rusa · Ana con Laura'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('la manicurista confirma su ítem desde la agenda', (tester) async {
    await _pump(
      tester,
      const AgendaPage(),
      user: _user(roles: const ['manicurist'], id: '3'),
    );

    expect(find.text('Pendiente de confirmar'), findsWidgets);
    expect(find.text('Reasignar'), findsNothing);

    await tester.tap(find.text('Confirmar'));
    await _settle(tester);

    final (method, path, body) = _requests.last;
    expect((method, path), ('PUT', '/api/admin/appointment-items/5/status'));
    expect(body, {'status': 'confirmed', 'reason': ''});
    expect(find.text('Confirmada'), findsWidgets);
    expect(find.text('Empezar'), findsOneWidget);
  });

  testWidgets('al terminar, la manicurista cierra el servicio con sus extras y un ajuste con motivo', (tester) async {
    _agenda = [_appointment('in_progress')];
    await _pump(
      tester,
      const AgendaPage(),
      user: _user(roles: const ['manicurist'], id: '3'),
      keepAgenda: true,
    );

    await tester.tap(find.text('Terminar'));
    await _settle(tester);
    expect(find.text('Terminar Manicure rusa'), findsOneWidget);
    expect(find.text('Piedras +\$6.000'), findsOneWidget);

    await tester.tap(find.text('Agregar cargo o descuento'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Descuento'));
    await tester.enterText(find.widgetWithText(TextField, 'Concepto'), 'Uña rota');
    await tester.enterText(find.widgetWithText(TextField, 'Valor (pesos)'), '5000');
    await tester.tap(find.text('Agregar'));
    await tester.pumpAndSettle();
    expect(find.text('El motivo es obligatorio.'), findsOneWidget);
    await tester.enterText(find.widgetWithText(TextField, 'Motivo'), 'Se rompió al limar');
    await tester.tap(find.text('Agregar'));
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(FilledButton, 'Terminar'));
    await _settle(tester);

    final (method, path, body) = _requests.last;
    expect((method, path), ('PUT', '/api/admin/appointment-items/5/closure'));
    expect(body, {
      'service_id': '1',
      'extra_ids': ['7'],
      'adjustments': [
        {'kind': 'discount', 'description': 'Uña rota', 'amount': 5000, 'reason': 'Se rompió al limar'},
      ],
    });
    expect(find.text('Completada'), findsWidgets);
  });

  testWidgets('el encargado puede reasignar y agendar', (tester) async {
    await _pump(
      tester,
      const AgendaPage(),
      user: _user(roles: const ['admin'], id: '1'),
    );

    expect(find.text('Reasignar'), findsOneWidget);
    expect(find.text('Confirmar'), findsOneWidget);
    expect(find.text('Agendar'), findsOneWidget);
  });

  testWidgets('el cliente cancela dentro del plazo desde el detalle', (tester) async {
    final appointment = Appointment.fromJson(
      _appointment('pending', changeUntil: DateTime.now().toUtc().add(const Duration(hours: 5))),
    );
    await _pump(tester, AppointmentDetailPage(appointment: appointment));

    expect(find.textContaining('Puedes cancelar o reprogramar hasta'), findsOneWidget);
    await tester.tap(find.text('Cancelar cita'));
    await tester.pumpAndSettle();
    expect(find.text('Se libera el horario al momento.'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Cancelar cita'));
    await _settle(tester);

    final (method, path, body) = _requests.last;
    expect((method, path), ('POST', '/api/appointments/9/cancellation'));
    expect(body, {'item_ids': <Object?>[], 'reason': ''});
    expect(find.text('Cancelada'), findsWidgets);
  });

  testWidgets('fuera de plazo el cliente envía una solicitud con motivo', (tester) async {
    final appointment = Appointment.fromJson(
      _appointment('confirmed', changeUntil: DateTime.now().toUtc().subtract(const Duration(hours: 1))),
    );
    await _pump(tester, AppointmentDetailPage(appointment: appointment));

    await tester.tap(find.text('Solicitar cancelación'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Enviar solicitud'));
    await tester.pumpAndSettle();
    expect(find.text('Escribe el motivo.'), findsOneWidget);
    expect(_requests.where((r) => r.$2.endsWith('/cancellation')), isEmpty);

    await tester.enterText(find.byType(TextField), 'Me salió un viaje');
    await tester.tap(find.widgetWithText(FilledButton, 'Enviar solicitud'));
    await _settle(tester);
    expect(_requests.last.$3, {'item_ids': <Object?>[], 'reason': 'Me salió un viaje'});
  });

  testWidgets('el encargado aprueba una cancelación con el recargo sugerido', (tester) async {
    _agenda = [
      _appointment(
        'confirmed',
        requests: [
          {
            'id': '3',
            'kind': 'cancel',
            'item_ids': ['5'],
            'reason': 'Me salió un viaje',
            'status': 'pending',
            'suggested_surcharge': 10200,
            'created_at': DateTime.now().toUtc().toIso8601String(),
          },
        ],
      ),
    ];
    await _pump(
      tester,
      const AgendaPage(),
      user: _user(roles: const ['admin'], id: '1'),
      keepAgenda: true,
    );

    expect(find.text('Motivo: Me salió un viaje'), findsOneWidget);
    await tester.tap(find.text('Aprobar'));
    await tester.pumpAndSettle();
    expect(find.text('10200'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Aprobar'));
    await _settle(tester);

    final (method, path, body) = _requests.last;
    expect((method, path), ('PUT', '/api/admin/appointment-requests/3'));
    expect(body, {'status': 'approved', 'note': '', 'surcharge': 10200});
  });
}
