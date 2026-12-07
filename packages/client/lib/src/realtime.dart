import 'dart:async';
import 'dart:convert';
import 'dart:math';

import 'package:web_socket_channel/web_socket_channel.dart';

/// Un evento que llegó por WebSocket: [event] en [channel], con [data].
final class RealtimeEvent {
  const RealtimeEvent(this.channel, this.event, this.data);

  final String channel;
  final String event;
  final Map<String, Object?> data;
}

/// Pide la firma de un canal privado al backend (`POST /broadcasting/auth`)
/// y devuelve el campo `auth` de la respuesta.
typedef ChannelAuthorizer = Future<String> Function(String socketId, String channel);

/// Cliente del protocolo de Pusher, el que habla Reverb: se conecta, se
/// suscribe a los canales privados con la firma del backend, responde los
/// ping y se reconecta solo (1 s, 2 s, 4 s... hasta 30 s) si se cae.
class RealtimeClient {
  RealtimeClient({
    required this.uri,
    required this.authorize,
    WebSocketChannel Function(Uri uri)? connect,
  }) : _connect = connect ?? WebSocketChannel.connect;

  final Uri uri;
  final ChannelAuthorizer authorize;
  final WebSocketChannel Function(Uri uri) _connect;

  final _events = StreamController<RealtimeEvent>.broadcast();
  final _connected = StreamController<bool>.broadcast();
  final _channels = <String>{};

  WebSocketChannel? _socket;
  StreamSubscription<Object?>? _subscription;
  String? _socketId;
  Timer? _retry;
  Timer? _ping;
  var _attempt = 0;
  var _closed = false;

  /// Los eventos de todos los canales suscritos.
  Stream<RealtimeEvent> get events => _events.stream;

  /// `true` al conectarse (y al reconectarse: conviene volver a cargar lo
  /// que pudo llegar mientras no había conexión), `false` al caerse.
  Stream<bool> get connection => _connected.stream;

  bool get isConnected => _socketId != null;

  void start() {
    _closed = false;
    if (_socket == null) _open();
  }

  /// Se suscribe al canal privado [name] (sin `private-`), también después
  /// de cada reconexión.
  void subscribe(String name) {
    final channel = 'private-$name';
    if (_channels.add(channel) && _socketId != null) unawaited(_subscribe(channel));
  }

  void unsubscribe(String name) {
    final channel = 'private-$name';
    if (_channels.remove(channel) && _socketId != null) {
      _send({
        'event': 'pusher:unsubscribe',
        'data': {'channel': channel},
      });
    }
  }

  Future<void> close() async {
    _closed = true;
    _retry?.cancel();
    _ping?.cancel();
    _channels.clear();
    await _drop();
    await _events.close();
    await _connected.close();
  }

  void _open() {
    try {
      final socket = _socket = _connect(uri);
      _subscription = socket.stream.listen(_onFrame, onError: (_) => _reconnect(), onDone: _reconnect);
    } on Object {
      _reconnect();
    }
  }

  void _onFrame(Object? frame) {
    if (frame is! String) return;
    final Map<String, Object?> message;
    try {
      message = jsonDecode(frame) as Map<String, Object?>;
    } on FormatException {
      return;
    }
    final event = message['event'] as String? ?? '';
    final data = _data(message['data']);
    switch (event) {
      case 'pusher:connection_established':
        _socketId = data['socket_id'] as String?;
        _attempt = 0;
        _keepAlive((data['activity_timeout'] as num?)?.toInt() ?? 30);
        for (final channel in _channels) {
          unawaited(_subscribe(channel));
        }
        if (!_connected.isClosed) _connected.add(true);
      case 'pusher:ping':
        _send({'event': 'pusher:pong', 'data': <String, Object?>{}});
      case 'pusher:error':
        // 4000-4099: no reintentar (llave mala, app apagada).
        final code = (data['code'] as num?)?.toInt() ?? 0;
        if (code >= 4000 && code < 4100) _closed = true;
      default:
        if (event.startsWith('pusher')) return;
        final channel = message['channel'] as String? ?? '';
        if (!_events.isClosed) _events.add(RealtimeEvent(channel, event, data));
    }
  }

  Future<void> _subscribe(String channel) async {
    final socketId = _socketId;
    if (socketId == null) return;
    try {
      final auth = await authorize(socketId, channel);
      if (_socketId != socketId || !_channels.contains(channel)) return;
      _send({
        'event': 'pusher:subscribe',
        'data': {'channel': channel, 'auth': auth},
      });
    } on Object {
      // Sin sesión o sin permiso: el canal se queda sin suscribir.
    }
  }

  void _keepAlive(int seconds) {
    _ping?.cancel();
    _ping = Timer.periodic(Duration(seconds: max(10, seconds - 5)), (_) {
      _send({'event': 'pusher:ping', 'data': <String, Object?>{}});
    });
  }

  void _send(Map<String, Object?> message) {
    try {
      _socket?.sink.add(jsonEncode(message));
    } on Object {
      _reconnect();
    }
  }

  Future<void> _drop() async {
    _socketId = null;
    _ping?.cancel();
    await _subscription?.cancel();
    _subscription = null;
    final socket = _socket;
    _socket = null;
    try {
      await socket?.sink.close();
    } on Object {
      // Ya estaba cerrado.
    }
  }

  void _reconnect() {
    final wasConnected = _socketId != null;
    unawaited(_drop());
    if (wasConnected && !_connected.isClosed) _connected.add(false);
    if (_closed || (_retry?.isActive ?? false)) return;
    final delay = Duration(seconds: min(30, 1 << min(_attempt, 5)));
    _attempt++;
    _retry = Timer(delay, () {
      if (!_closed) _open();
    });
  }

  /// Pusher manda `data` como texto JSON dentro del JSON.
  static Map<String, Object?> _data(Object? data) => switch (data) {
    final String text when text.isNotEmpty => switch (_tryDecode(text)) {
      final Map<String, Object?> map => map,
      _ => const {},
    },
    final Map<String, Object?> map => map,
    _ => const {},
  };

  static Object? _tryDecode(String text) {
    try {
      return jsonDecode(text);
    } on FormatException {
      return null;
    }
  }
}
