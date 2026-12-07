import 'dart:async';
import 'dart:convert';

import 'package:client/client.dart';
import 'package:stream_channel/stream_channel.dart';
import 'package:test/test.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

/// Un WebSocket de mentira: [server] es el lado de Reverb.
class _FakeSocket extends StreamChannelMixin<dynamic> implements WebSocketChannel {
  _FakeSocket(this._local);

  final StreamChannel<dynamic> _local;

  @override
  Stream<dynamic> get stream => _local.stream;

  @override
  WebSocketSink get sink => _Sink(_local.sink);

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _Sink extends DelegatingStreamSink implements WebSocketSink {
  _Sink(super.sink);

  @override
  Future<void> close([int? closeCode, String? closeReason]) => super.close();
}

class DelegatingStreamSink implements StreamSink<dynamic> {
  DelegatingStreamSink(this._sink);
  final StreamSink<dynamic> _sink;
  @override
  void add(dynamic event) => _sink.add(event);
  @override
  void addError(Object error, [StackTrace? stackTrace]) => _sink.addError(error, stackTrace);
  @override
  Future<void> addStream(Stream<dynamic> stream) => _sink.addStream(stream);
  @override
  Future<void> close() => _sink.close();
  @override
  Future<void> get done => _sink.done;
}

void main() {
  test('subscribes with the backend signature and delivers events', () async {
    final controller = StreamChannelController<dynamic>();
    final sent = <Map<String, Object?>>[];
    controller.foreign.stream.listen((frame) => sent.add(jsonDecode(frame as String) as Map<String, Object?>));

    final client = RealtimeClient(
      uri: Uri.parse('ws://localhost:8080/app/key'),
      authorize: (socketId, channel) async => 'key:signed-$socketId-$channel',
      connect: (_) => _FakeSocket(controller.local),
    )..subscribe('users.7');
    final events = <RealtimeEvent>[];
    client.events.listen(events.add);
    client.start();

    controller.foreign.sink.add(
      jsonEncode({
        'event': 'pusher:connection_established',
        'data': jsonEncode({'socket_id': '1.2', 'activity_timeout': 30}),
      }),
    );
    await pumpEventQueue();
    expect(sent.single['event'], 'pusher:subscribe');
    expect(sent.single['data'], {'channel': 'private-users.7', 'auth': 'key:signed-1.2-private-users.7'});

    controller.foreign.sink.add(
      jsonEncode({
        'event': 'message.created',
        'channel': 'private-users.7',
        'data': jsonEncode({'id': '5', 'body': 'Hola'}),
      }),
    );
    controller.foreign.sink.add(jsonEncode({'event': 'pusher:ping', 'data': '{}'}));
    await pumpEventQueue();

    expect(events.single.event, 'message.created');
    expect(events.single.data['body'], 'Hola');
    expect(sent.last['event'], 'pusher:pong');
    await client.close();
  });
}
