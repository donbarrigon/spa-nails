import 'dart:typed_data';

import 'package:shared/shared.dart';

import 'api_client.dart';

/// Mensajes: `/api/conversations/...`. El cliente habla con el spa; el
/// personal también se escribe directo y arma grupos.
class ChatApi {
  ChatApi(this._api);

  final ApiClient _api;

  /// La URL completa de un archivo del chat ([ChatAttachment.url]).
  Uri resolve(String url) => _api.baseUrl.resolve(url);

  /// Las conversaciones del usuario, la más reciente primero.
  Future<List<Conversation>> conversations() async => [
    for (final json in (await _api.get('/api/conversations')).body! as List<Object?>)
      Conversation.fromJson(json! as Map<String, Object?>),
  ];

  Future<Conversation> conversation(String id) async =>
      Conversation.fromJson((await _api.get('/api/conversations/$id')).json);

  /// La conversación del cliente con el spa (la crea la primera vez).
  Future<Conversation> spa() => _open({'kind': 'customer'});

  /// Para el personal: la conversación de [customerId] con el spa.
  Future<Conversation> withCustomer(String customerId) => _open({'kind': 'customer', 'customer_id': customerId});

  /// Un directo con otra persona del spa.
  Future<Conversation> direct(String userId) => _open({'kind': 'direct', 'user_id': userId});

  /// Un grupo nuevo; `403` sin el permiso de crear grupos.
  Future<Conversation> createGroup(String title, List<String> memberIds) =>
      _open({'kind': 'group', 'title': title.trim(), 'member_ids': memberIds});

  Future<Conversation> _open(Map<String, Object?> body) async =>
      Conversation.fromJson((await _api.post('/api/conversations', body)).json);

  Future<Conversation> rename(String id, String title) async =>
      Conversation.fromJson((await _api.put('/api/conversations/$id', {'title': title.trim()})).json);

  Future<Conversation> addMembers(String id, List<String> userIds) async =>
      Conversation.fromJson((await _api.post('/api/conversations/$id/members', {'user_ids': userIds})).json);

  /// Saca a [userId] del grupo; con el propio ID, salirse.
  Future<void> removeMember(String id, String userId) => _api.delete('/api/conversations/$id/members/$userId');

  /// Los mensajes más recientes, o los anteriores a [before], del más viejo
  /// al más nuevo.
  Future<List<ChatMessage>> messages(String id, {String? before}) async {
    final query = before == null ? '' : '?before=$before';
    return [
      for (final json in (await _api.get('/api/conversations/$id/messages$query')).body! as List<Object?>)
        ChatMessage.fromJson(json! as Map<String, Object?>),
    ];
  }

  Future<ChatMessage> sendText(String id, String text) async => ChatMessage.fromJson(
    (await _api.post('/api/conversations/$id/messages', {'kind': 'text', 'body': text.trim()})).json,
  );

  /// Manda una foto, un archivo o una nota de voz ([kind]); [caption] es el
  /// pie opcional. Hasta 15 MB.
  Future<ChatMessage> sendFile(
    String id, {
    required MessageKind kind,
    required Uint8List bytes,
    required String filename,
    String caption = '',
    Duration? duration,
  }) async => ChatMessage.fromJson(
    (await _api.upload(
      '/api/conversations/$id/messages',
      method: 'POST',
      field: 'file',
      bytes: bytes,
      filename: filename,
      fields: {
        'kind': kind.value,
        'body': caption.trim(),
        if (duration != null) 'duration_ms': '${duration.inMilliseconds}',
      },
    )).json,
  );

  Future<void> markRead(String id) => _api.put('/api/conversations/$id/read');

  /// A quién escribirle: sin [query], el personal; con él, también clientes
  /// (si se pueden agregar a grupos).
  Future<List<Participant>> contacts([String query = '']) async => [
    for (final json
        in (await _api.get('/api/contacts?${Uri(queryParameters: {'q': query.trim()}).query}')).body! as List<Object?>)
      Participant.fromJson(json! as Map<String, Object?>),
  ];
}

/// La campana, los dispositivos que reciben push y la configuración del
/// servidor.
class NotificationsApi {
  NotificationsApi(this._api);

  final ApiClient _api;

  Future<Inbox> inbox() async => Inbox.fromJson((await _api.get('/api/notifications')).json);

  Future<void> markRead(String id) => _api.put('/api/notifications/$id/read');

  Future<void> markAllRead() => _api.put('/api/notifications/read');

  /// Registra este dispositivo: el token de FCM ([kind] `fcm`) o la
  /// suscripción Web Push del navegador (`webpush`, con [p256dh] y [auth]).
  Future<void> subscribe({
    required String kind,
    required String endpoint,
    String p256dh = '',
    String auth = '',
    String platform = '',
  }) => _api.post('/api/push-subscription', {
    'kind': kind,
    'endpoint': endpoint,
    'keys': {'p256dh': p256dh, 'auth': auth},
    'platform': platform,
  });

  Future<void> unsubscribe(String endpoint) => _api.delete('/api/push-subscription', {'endpoint': endpoint});

  /// La firma para suscribirse al canal privado [channel] (`private-...`)
  /// con la sesión; para [RealtimeClient.authorize].
  Future<String> authorizeChannel(String socketId, String channel) async =>
      (await _api.post('/broadcasting/auth', {'socket_id': socketId, 'channel_name': channel})).json['auth']! as String;

  Future<ClientConfig> config() async => ClientConfig.fromJson((await _api.get('/api/client-config')).json);
}
