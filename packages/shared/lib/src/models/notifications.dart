import 'bson.dart';

/// Un aviso de la campana. [link] es la pantalla que abre (ver [AppLink]).
final class AppNotification {
  const AppNotification({
    required this.id,
    required this.kind,
    required this.title,
    required this.body,
    required this.link,
    required this.createdAt,
    this.readAt,
  });

  final String id;
  final String kind;
  final String title;
  final String body;
  final String link;
  final DateTime createdAt;
  final DateTime? readAt;

  bool get isRead => readAt != null;

  AppNotification markRead() => AppNotification(
    id: id,
    kind: kind,
    title: title,
    body: body,
    link: link,
    createdAt: createdAt,
    readAt: readAt ?? DateTime.now().toUtc(),
  );

  factory AppNotification.fromJson(Map<String, Object?> json) => AppNotification(
    id: readId(json['id']),
    kind: json['kind'] as String? ?? '',
    title: json['title'] as String? ?? '',
    body: json['body'] as String? ?? '',
    link: json['link'] as String? ?? '',
    createdAt: readDate(json['created_at']),
    readAt: readDateOrNull(json['read_at']),
  );
}

/// La campana: los últimos avisos y los contadores.
final class Inbox {
  const Inbox({this.notifications = const [], this.unread = 0, this.unreadMessages = 0});

  final List<AppNotification> notifications;
  final int unread;

  /// Conversaciones con mensajes sin leer.
  final int unreadMessages;

  factory Inbox.fromJson(Map<String, Object?> json) => Inbox(
    notifications: [
      for (final n in json['notifications'] as List<Object?>? ?? const [])
        AppNotification.fromJson(n! as Map<String, Object?>),
    ],
    unread: (json['unread'] as num?)?.toInt() ?? 0,
    unreadMessages: (json['unread_messages'] as num?)?.toInt() ?? 0,
  );
}

/// La pantalla a la que lleva un aviso: el backend manda rutas como
/// `/messages/3`; cada app las traduce a su navegación.
sealed class AppLink {
  const AppLink();

  static AppLink parse(String link) {
    final segments = Uri.tryParse(link)?.pathSegments.where((s) => s.isNotEmpty).toList() ?? const [];
    return switch (segments) {
      ['messages', final id] => ConversationLink(id),
      ['messages'] => const MessagesLink(),
      ['appointments', final id] => AppointmentLink(id),
      ['agenda', 'appointments', final id] => StaffAppointmentLink(id),
      ['accounts', final id] => AccountLink(id),
      ['notifications'] => const NotificationsLink(),
      ['services'] => const ServicesLink(),
      ['supplies'] => const SuppliesLink(),
      _ => const UnknownLink(),
    };
  }
}

final class ConversationLink extends AppLink {
  const ConversationLink(this.id);
  final String id;
}

final class MessagesLink extends AppLink {
  const MessagesLink();
}

/// Una cita en "Mis citas".
final class AppointmentLink extends AppLink {
  const AppointmentLink(this.id);
  final String id;
}

/// Una cita en la agenda del personal.
final class StaffAppointmentLink extends AppLink {
  const StaffAppointmentLink(this.id);
  final String id;
}

/// Una cuenta en "Mis cuentas".
final class AccountLink extends AppLink {
  const AccountLink(this.id);
  final String id;
}

final class NotificationsLink extends AppLink {
  const NotificationsLink();
}

/// El catálogo: lo abren los avisos de promociones.
final class ServicesLink extends AppLink {
  const ServicesLink();
}

/// Los insumos del spa: lo abren los avisos de pedidos internos.
final class SuppliesLink extends AppLink {
  const SuppliesLink();
}

final class UnknownLink extends AppLink {
  const UnknownLink();
}

/// Lo que la app y la web leen del servidor para conectarse.
/// Por dónde llega un aviso fuera de la campana.
enum NoticeChannel {
  push('Notificación en el celular o el navegador'),
  email('Correo'),
  whatsapp('WhatsApp');

  const NoticeChannel(this.label);

  final String label;

  static NoticeChannel? tryParse(Object? value) => values.where((c) => c.name == value).firstOrNull;
}

/// Por dónde recibe avisos el usuario (`notifications` del backend). Los de
/// sus citas van siempre a la campana y como push; [appointments] suma correo
/// o WhatsApp. Las promociones solo llegan por los canales de [promotions].
final class NoticeSettings {
  const NoticeSettings({this.appointments = const {}, this.promotions = const {}});

  final Set<NoticeChannel> appointments;
  final Set<NoticeChannel> promotions;

  factory NoticeSettings.fromJson(Map<String, Object?> json) => NoticeSettings(
    appointments: {for (final c in json['appointments'] as List<Object?>? ?? const []) ?NoticeChannel.tryParse(c)},
    promotions: {
      for (final c in json['promotions'] as List<Object?>? ?? const [])
        ?NoticeChannel.tryParse((c as Map<String, Object?>?)?['channel']),
    },
  );

  NoticeSettings copyWith({Set<NoticeChannel>? appointments, Set<NoticeChannel>? promotions}) =>
      NoticeSettings(appointments: appointments ?? this.appointments, promotions: promotions ?? this.promotions);

  Map<String, Object?> toJson() => {
    'appointments': [for (final c in appointments) c.name],
    'promotions': [for (final c in promotions) c.name],
  };
}

final class ClientConfig {
  const ClientConfig({
    this.realtime,
    this.webPushPublicKey = '',
    this.contactPhone = '',
    this.contactWhatsApp = '',
    this.whatsAppAppointments = false,
    this.whatsAppPromotions = false,
  });

  /// `null` si el servidor no tiene WebSockets: se actualiza al abrir.
  final RealtimeConfig? realtime;
  final String webPushPublicKey;

  /// Números del spa para llamar y escribir por WhatsApp; vacíos = sin botón.
  final String contactPhone;
  final String contactWhatsApp;

  /// Si se puede elegir WhatsApp para los avisos de citas y las promociones:
  /// el spa tiene las plantillas aprobadas por Meta.
  final bool whatsAppAppointments;
  final bool whatsAppPromotions;

  factory ClientConfig.fromJson(Map<String, Object?> json) {
    final realtime = json['realtime'] as Map<String, Object?>? ?? const {};
    final contact = json['contact'] as Map<String, Object?>? ?? const {};
    final whatsApp = json['whatsapp_notices'] as Map<String, Object?>? ?? const {};
    return ClientConfig(
      realtime: realtime['enabled'] == true ? RealtimeConfig.fromJson(realtime) : null,
      webPushPublicKey: json['webpush_public_key'] as String? ?? '',
      contactPhone: contact['phone'] as String? ?? '',
      contactWhatsApp: contact['whatsapp'] as String? ?? '',
      whatsAppAppointments: whatsApp['appointments'] == true,
      whatsAppPromotions: whatsApp['promotions'] == true,
    );
  }
}

/// El servidor de WebSockets (Reverb, protocolo de Pusher).
final class RealtimeConfig {
  const RealtimeConfig({required this.key, required this.host, required this.port, required this.scheme});

  final String key;
  final String host;
  final int port;
  final String scheme;

  /// `ws://host:port/app/key?protocol=7`. Si el servidor dice `localhost`
  /// y la app llega a la API por otra dirección (el emulador de Android o un
  /// celular en la red), se usa la de la API.
  Uri socketUri({Uri? apiBase}) {
    var h = host;
    if ((h == 'localhost' || h == '127.0.0.1') && apiBase != null && apiBase.host.isNotEmpty) h = apiBase.host;
    return Uri(
      scheme: scheme == 'https' ? 'wss' : 'ws',
      host: h,
      port: port,
      path: '/app/$key',
      queryParameters: {'protocol': '7', 'client': 'dart', 'version': '1.0'},
    );
  }

  factory RealtimeConfig.fromJson(Map<String, Object?> json) => RealtimeConfig(
    key: json['key'] as String? ?? '',
    host: json['host'] as String? ?? 'localhost',
    port: (json['port'] as num?)?.toInt() ?? 8080,
    scheme: json['scheme'] as String? ?? 'http',
  );
}

/// Enlaces para llamar y escribir: `tel:` y `wa.me`.
abstract final class ContactLinks {
  static Uri call(String phone) => Uri(scheme: 'tel', path: phone);

  /// WhatsApp quiere el número sin + ni espacios.
  static Uri whatsApp(String phone, {String text = ''}) =>
      Uri.https('wa.me', '/${phone.replaceAll(RegExp(r'[^0-9]'), '')}', text.isEmpty ? null : {'text': text});
}
