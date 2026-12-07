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
import 'package:spa_nails_mobile/features/messages/conversation_page.dart';
import 'package:spa_nails_mobile/features/messages/conversations_page.dart';
import 'package:spa_nails_mobile/features/notifications/notifications_page.dart';

SessionUser _user({
  required String id,
  required String name,
  List<String> roles = const ['customer'],
  List<String> permissions = const [],
}) => SessionUser(
  id: id,
  nickname: name.toLowerCase(),
  name: name,
  avatar: '',
  email: '${name.toLowerCase()}@correo.com',
  phone: '',
  roles: roles,
  permissions: permissions,
  isEmployee: roles.contains('manicurist'),
  createdAt: DateTime.utc(2026),
  updatedAt: DateTime.utc(2026),
);

final _ana = _user(id: '1', name: 'Ana');
final _laura = _user(id: '3', name: 'Laura', roles: const ['manicurist'], permissions: const ['conversations.viewAny']);

final _now = DateTime.now().toUtc();

Map<String, Object?> _person(String id, String name, {String role = 'Cliente', bool staff = false}) => {
  'id': id,
  'name': name,
  'avatar': '',
  'role': role,
  'is_staff': staff,
  'phone': staff ? '' : '+573001234567',
};

Map<String, Object?> _message(String id, Map<String, Object?> sender, String body) => {
  'id': id,
  'conversation_id': '7',
  'kind': 'text',
  'body': body,
  'attachment': null,
  'sender': sender,
  'created_at': _now.toIso8601String(),
};

/// Lo que pidió la pantalla: método, ruta y cuerpo.
final _requests = <(String, String, Object?)>[];

Future<void> _pump(
  WidgetTester tester,
  Widget page, {
  required SessionUser user,
  required Map<String, Object?> conversation,
  List<Map<String, Object?>> messages = const [],
  List<Map<String, Object?>> conversations = const [],
}) async {
  tester.view.physicalSize = const Size(420, 1000);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  _requests.clear();

  final api = ApiClient(
    baseUrl: Uri.parse('https://api.test'),
    httpClient: MockClient((r) async {
      final body = r.body.isEmpty ? null : jsonDecode(r.body);
      _requests.add((r.method, r.url.path, body));
      final (status, response) = switch ((r.method, r.url.path)) {
        (_, '/api/csrf-cookie') => (200, <String, Object?>{}),
        ('GET', '/api/conversations') => (200, conversations),
        ('POST', '/api/conversations') => (201, conversation),
        ('GET', '/api/conversations/7') => (200, conversation),
        ('GET', '/api/conversations/7/messages') => (200, messages),
        ('POST', '/api/conversations/7/messages') => (
          201,
          _message('99', _person(user.id, user.name), (body! as Map)['body'] as String),
        ),
        ('PUT', '/api/conversations/7/read') => (204, null),
        ('GET', '/api/notifications') => (
          200,
          {
            'notifications': [
              {
                'id': '4',
                'kind': 'appointment.confirmed',
                'title': 'Tu cita está confirmada',
                'body': 'Laura confirmó tu manicure del martes.',
                'link': '/notifications',
                'read_at': null,
                'created_at': _now.toIso8601String(),
              },
            ],
            'unread': 1,
            'unread_messages': 0,
          },
        ),
        ('PUT', '/api/notifications/4/read') => (204, null),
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
    ..add(SessionStarted(user, remember: false));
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

/// Si la pantalla pidió [method] [path] con [body].
bool _sent(String method, String path, [Object? body]) =>
    _requests.any((r) => r.$1 == method && r.$2 == path && jsonEncode(r.$3) == jsonEncode(body));

/// Deja correr los temporizadores (ej. el del contador) antes de terminar.
Future<void> _finish(WidgetTester tester) async {
  await tester.pumpWidget(const SizedBox());
  await tester.pump(const Duration(seconds: 2));
}

/// Deja responder al cliente HTTP falso y redibuja.
Future<void> _settle(WidgetTester tester) async {
  for (var i = 0; i < 3; i++) {
    await tester.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await tester.pumpAndSettle();
  }
}

final _spaConversation = {
  'id': '7',
  'kind': 'customer',
  'title': 'MR Nails',
  'avatar': '',
  'customer': _person('1', 'Ana'),
  'members': <Object?>[],
  'last_message': null,
  'last_message_at': null,
  'unread': 0,
  'created_by': null,
  'can_manage': false,
};

void main() {
  testWidgets('el cliente le escribe al spa y ve quién le responde', (tester) async {
    await _pump(
      tester,
      const ConversationsPage(),
      user: _ana,
      conversation: _spaConversation,
      messages: [_message('5', _person('3', 'Laura', role: 'Manicurista', staff: true), 'Hola Ana, ¿en qué te ayudo?')],
    );

    // Sin conversación todavía: se ofrece escribirle al spa.
    expect(find.text('Escríbele al spa'), findsOneWidget);
    await tester.tap(find.text('Escríbele al spa'));
    await _settle(tester);

    expect(_sent('POST', '/api/conversations', {'kind': 'customer'}), isTrue);
    // El mini perfil de quien responde: nombre y rol.
    expect(find.textContaining('Laura'), findsWidgets);
    expect(find.textContaining('Manicurista'), findsOneWidget);
    expect(find.text('Hola Ana, ¿en qué te ayudo?'), findsOneWidget);
    expect(_requests.where((r) => r.$1 == 'PUT' && r.$2 == '/api/conversations/7/read'), isNotEmpty);

    await tester.enterText(find.byType(TextField), '¿Tienen turno el sábado?');
    await tester.pump();
    await tester.tap(find.byTooltip('Enviar'));
    await _settle(tester);

    expect(
      _sent('POST', '/api/conversations/7/messages', {'kind': 'text', 'body': '¿Tienen turno el sábado?'}),
      isTrue,
    );
    expect(find.text('¿Tienen turno el sábado?'), findsOneWidget);
    await _finish(tester);
  });

  testWidgets('el personal ve la conversación del cliente con llamar y WhatsApp', (tester) async {
    await _pump(
      tester,
      const ConversationPage(conversationId: '7'),
      user: _laura,
      conversation: {..._spaConversation, 'title': 'Ana'},
      messages: [_message('5', _person('1', 'Ana'), 'Quiero cambiar mi cita')],
    );

    expect(find.text('Quiero cambiar mi cita'), findsOneWidget);
    expect(find.byTooltip('Llamar'), findsOneWidget);
    expect(find.byTooltip('WhatsApp'), findsOneWidget);
    expect(find.byTooltip('Nota de voz'), findsOneWidget);
    await _finish(tester);
  });

  testWidgets('la lista muestra lo último y los no leídos', (tester) async {
    await _pump(
      tester,
      const ConversationsPage(),
      user: _laura,
      conversation: _spaConversation,
      conversations: [
        {
          ..._spaConversation,
          'title': 'Ana',
          'last_message': _message('5', _person('1', 'Ana'), 'Quiero cambiar mi cita'),
          'last_message_at': _now.toIso8601String(),
          'unread': 2,
        },
      ],
    );

    expect(find.text('Ana'), findsOneWidget);
    expect(find.text('Ana: Quiero cambiar mi cita'), findsOneWidget);
    expect(find.text('2'), findsOneWidget);
    expect(find.text('Nuevo'), findsOneWidget);
    await _finish(tester);
  });

  testWidgets('la campana lista los avisos y tocar uno lo marca leído', (tester) async {
    await _pump(tester, const NotificationsPage(), user: _ana, conversation: _spaConversation);

    expect(find.text('Tu cita está confirmada'), findsOneWidget);
    await tester.tap(find.text('Tu cita está confirmada'));
    await _settle(tester);

    expect(_sent('PUT', '/api/notifications/4/read'), isTrue);
    await _finish(tester);
  });
}
