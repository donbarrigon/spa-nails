import 'bson.dart';

/// Quién habla en una conversación.
enum ConversationKind {
  /// El cliente con el spa: la atiende todo el personal.
  customer('customer'),

  /// Un grupo con nombre, interno o con clientes.
  group('group'),

  /// Dos personas del spa.
  direct('direct');

  const ConversationKind(this.value);

  final String value;

  static ConversationKind parse(Object? value) =>
      values.firstWhere((k) => k.value == value, orElse: () => ConversationKind.customer);
}

/// Qué lleva un mensaje.
enum MessageKind {
  text('text'),
  image('image'),
  file('file'),

  /// Nota de voz.
  audio('audio'),

  /// Lo escribe la app: "Laura agregó a Ana".
  system('system');

  const MessageKind(this.value);

  final String value;

  static MessageKind parse(Object? value) => values.firstWhere((k) => k.value == value, orElse: () => MessageKind.text);
}

/// El mini perfil de alguien en el chat.
final class Participant {
  const Participant({
    required this.id,
    required this.name,
    this.avatar = '',
    this.role = '',
    this.isStaff = false,
    this.phone = '',
  });

  final String id;
  final String name;

  /// URL relativa (`/storage/...`) o vacía.
  final String avatar;

  /// "Cliente", "Manicurista", "Encargado" o "Administrador".
  final String role;
  final bool isStaff;

  /// Solo lo ve el personal.
  final String phone;

  String get initials {
    final words = name.trim().split(RegExp(r'\s+')).where((w) => w.isNotEmpty).toList();
    if (words.isEmpty) return '?';
    return (words.first[0] + (words.length > 1 ? words.last[0] : '')).toUpperCase();
  }

  factory Participant.fromJson(Map<String, Object?> json) => Participant(
    id: readId(json['id']),
    name: json['name'] as String? ?? '',
    avatar: json['avatar'] as String? ?? '',
    role: json['role'] as String? ?? '',
    isStaff: json['is_staff'] as bool? ?? false,
    phone: json['phone'] as String? ?? '',
  );
}

/// El archivo de un mensaje: se descarga de [url] con la sesión.
final class ChatAttachment {
  const ChatAttachment({required this.url, required this.name, this.mime = '', this.size = 0, this.durationMs = 0});

  final String url;
  final String name;
  final String mime;
  final int size;

  /// Lo que dura una nota de voz.
  final int durationMs;

  Duration get duration => Duration(milliseconds: durationMs);

  /// `1,2 MB`, `350 KB`.
  String get sizeLabel {
    if (size >= 1024 * 1024) return '${(size / (1024 * 1024)).toStringAsFixed(1).replaceAll('.', ',')} MB';
    return '${(size / 1024).ceil()} KB';
  }

  factory ChatAttachment.fromJson(Map<String, Object?> json) => ChatAttachment(
    url: json['url'] as String? ?? '',
    name: json['name'] as String? ?? '',
    mime: json['mime'] as String? ?? '',
    size: (json['size'] as num?)?.toInt() ?? 0,
    durationMs: (json['duration_ms'] as num?)?.toInt() ?? 0,
  );
}

final class ChatMessage {
  const ChatMessage({
    required this.id,
    required this.conversationId,
    required this.kind,
    required this.body,
    required this.createdAt,
    this.attachment,
    this.sender,
  });

  final String id;
  final String conversationId;
  final MessageKind kind;
  final String body;
  final ChatAttachment? attachment;

  /// `null` en los mensajes del sistema.
  final Participant? sender;
  final DateTime createdAt;

  /// El mensaje en una línea, para la lista de conversaciones.
  String get preview => switch (kind) {
    MessageKind.image => body.isEmpty ? '📷 Foto' : '📷 $body',
    MessageKind.audio => '🎤 Nota de voz',
    MessageKind.file => '📎 ${attachment?.name ?? 'Archivo'}',
    _ => body,
  };

  factory ChatMessage.fromJson(Map<String, Object?> json) => ChatMessage(
    id: readId(json['id']),
    conversationId: readId(json['conversation_id']),
    kind: MessageKind.parse(json['kind']),
    body: json['body'] as String? ?? '',
    attachment: switch (json['attachment']) {
      final Map<String, Object?> a => ChatAttachment.fromJson(a),
      _ => null,
    },
    sender: switch (json['sender']) {
      final Map<String, Object?> s => Participant.fromJson(s),
      _ => null,
    },
    createdAt: readDate(json['created_at']),
  );
}

/// Una conversación desde los ojos de quien la pide.
final class Conversation {
  const Conversation({
    required this.id,
    required this.kind,
    required this.title,
    this.avatar = '',
    this.customer,
    this.members = const [],
    this.lastMessage,
    this.lastMessageAt,
    this.unread = 0,
    this.canManage = false,
  });

  final String id;
  final ConversationKind kind;

  /// El grupo, el cliente (para el personal), el spa (para el cliente) o
  /// el otro en un directo.
  final String title;
  final String avatar;
  final Participant? customer;
  final List<Participant> members;
  final ChatMessage? lastMessage;
  final DateTime? lastMessageAt;
  final int unread;

  /// Si se puede cambiar el nombre y los miembros.
  final bool canManage;

  /// Para el cliente: su conversación con el spa.
  bool get isWithSpa => kind == ConversationKind.customer && customer == null;

  Conversation copyWith({ChatMessage? lastMessage, int? unread}) => Conversation(
    id: id,
    kind: kind,
    title: title,
    avatar: avatar,
    customer: customer,
    members: members,
    lastMessage: lastMessage ?? this.lastMessage,
    lastMessageAt: lastMessage?.createdAt ?? lastMessageAt,
    unread: unread ?? this.unread,
    canManage: canManage,
  );

  factory Conversation.fromJson(Map<String, Object?> json) {
    final customer = switch (json['customer']) {
      final Map<String, Object?> c => Participant.fromJson(c),
      _ => null,
    };
    return Conversation(
      id: readId(json['id']),
      kind: ConversationKind.parse(json['kind']),
      title: json['title'] as String? ?? '',
      avatar: json['avatar'] as String? ?? '',
      customer: customer,
      members: [
        for (final m in json['members'] as List<Object?>? ?? const []) Participant.fromJson(m! as Map<String, Object?>),
      ],
      lastMessage: switch (json['last_message']) {
        final Map<String, Object?> m => ChatMessage.fromJson(m),
        _ => null,
      },
      lastMessageAt: readDateOrNull(json['last_message_at']),
      unread: (json['unread'] as num?)?.toInt() ?? 0,
      canManage: json['can_manage'] as bool? ?? false,
    );
  }
}
