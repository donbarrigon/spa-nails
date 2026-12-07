import 'dart:async';

import 'package:client/client.dart';
import 'package:flutter/foundation.dart';
import 'package:shared/shared.dart';

import 'push.dart';

/// Lo que llega en vivo mientras hay sesión: mensajes nuevos, avisos y los
/// contadores de no leídos. Se conecta al WebSocket del backend (Reverb);
/// si el servidor no lo tiene, revisa cada 30 s.
class LiveUpdates {
  LiveUpdates({required this._api, required this._chat, required this._notifications, required this._push});

  final ApiClient _api;
  final ChatApi _chat;
  final NotificationsApi _notifications;
  final PushNotifications _push;

  /// Los avisos y los contadores (campana y mensajes sin leer).
  final inbox = ValueNotifier(const Inbox());

  /// La configuración del servidor: números del spa, WebSocket.
  final config = ValueNotifier(const ClientConfig());

  final _messages = StreamController<ChatMessage>.broadcast();
  final _notices = StreamController<AppNotification>.broadcast();
  final _read = StreamController<String>.broadcast();
  final _resync = StreamController<void>.broadcast();

  RealtimeClient? _realtime;
  StreamSubscription<RealtimeEvent>? _events;
  StreamSubscription<bool>? _connection;
  Timer? _poll;
  Timer? _debounce;
  String? _userId;

  /// Mensajes nuevos de cualquier conversación del usuario, también los
  /// que él mandó desde otro dispositivo.
  Stream<ChatMessage> get messages => _messages.stream;

  /// Avisos nuevos de la campana.
  Stream<AppNotification> get notifications => _notices.stream;

  /// Conversaciones que el usuario leyó en otro dispositivo.
  Stream<String> get conversationRead => _read.stream;

  /// Volvió la conexión (o pasó el intervalo sin WebSocket): conviene
  /// recargar lo que esté en pantalla.
  Stream<void> get resync => _resync.stream;

  String? get userId => _userId;

  Future<void> start(SessionUser user) async {
    if (_userId == user.id) return;
    await stop();
    _userId = user.id;
    unawaited(refreshInbox());
    try {
      config.value = await _notifications.config();
    } on ApiException catch (e) {
      debugPrint('live: no client config: ${e.message}');
    }
    if (_userId != user.id) return;

    final realtime = config.value.realtime;
    if (realtime == null) {
      _poll = Timer.periodic(const Duration(seconds: 30), (_) {
        unawaited(refreshInbox());
        _resync.add(null);
      });
      return;
    }
    final client = _realtime = RealtimeClient(
      uri: realtime.socketUri(apiBase: _api.baseUrl),
      authorize: _notifications.authorizeChannel,
    )..subscribe('users.${user.id}');
    _events = client.events.listen(_onEvent);
    var first = true;
    _connection = client.connection.listen((connected) {
      if (!connected) return;
      // Al reconectar, lo que llegó sin conexión se recarga.
      if (!first) {
        unawaited(refreshInbox());
        _resync.add(null);
      }
      first = false;
    });
    client.start();
  }

  Future<void> stop() async {
    _userId = null;
    _poll?.cancel();
    _debounce?.cancel();
    await _events?.cancel();
    await _connection?.cancel();
    await _realtime?.close();
    _realtime = null;
    inbox.value = const Inbox();
  }

  Future<void> refreshInbox() async {
    try {
      inbox.value = await _notifications.inbox();
    } on ApiException catch (e) {
      debugPrint('live: inbox: ${e.message}');
    }
  }

  /// Marca leído el aviso en la campana local y en el servidor.
  Future<void> markNotificationRead(AppNotification notification) async {
    if (notification.isRead) return;
    final current = inbox.value;
    inbox.value = Inbox(
      notifications: [for (final n in current.notifications) n.id == notification.id ? n.markRead() : n],
      unread: current.unread > 0 ? current.unread - 1 : 0,
      unreadMessages: current.unreadMessages,
    );
    try {
      await _notifications.markRead(notification.id);
    } on ApiException catch (e) {
      debugPrint('live: mark read: ${e.message}');
    }
  }

  /// La conversación quedó leída: baja el contador.
  Future<void> markConversationRead(String conversationId) async {
    try {
      await _chat.markRead(conversationId);
    } on ApiException catch (e) {
      debugPrint('live: read: ${e.message}');
    }
    _refreshSoon();
  }

  void _onEvent(RealtimeEvent event) {
    switch (event.event) {
      case 'message.created':
        final message = ChatMessage.fromJson(event.data);
        _messages.add(message);
        final mine = message.sender?.id == _userId;
        if (!mine && message.conversationId != _push.activeConversation) {
          _refreshSoon();
          if (_push.showsLiveEvents) {
            unawaited(
              _push.show(
                title: message.sender?.name ?? 'Mensaje',
                body: message.preview,
                link: '/messages/${message.conversationId}',
              ),
            );
          }
        }
      case 'notification.created':
        final notice = AppNotification.fromJson(event.data);
        final current = inbox.value;
        inbox.value = Inbox(
          notifications: [notice, ...current.notifications],
          unread: current.unread + 1,
          unreadMessages: current.unreadMessages,
        );
        _notices.add(notice);
        if (_push.showsLiveEvents) unawaited(_push.show(title: notice.title, body: notice.body, link: notice.link));
      case 'conversation.read':
        if (event.data['conversation_id'] case final String id) _read.add(id);
        _refreshSoon();
    }
  }

  /// Varios mensajes seguidos piden el contador una sola vez.
  void _refreshSoon() {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 600), () => unawaited(refreshInbox()));
  }
}
