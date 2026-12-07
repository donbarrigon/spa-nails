import 'dart:async';
import 'dart:io';

import 'package:client/client.dart';
import 'package:file_picker/file_picker.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';
import 'package:path_provider/path_provider.dart';
import 'package:record/record.dart';
import 'package:shared/shared.dart';

import '../../components/message_banner.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart';
import 'chat_widgets.dart';
import 'group_info_page.dart';

/// Un chat: los mensajes (los más viejos se cargan al subir), y abajo para
/// escribir, mandar fotos, archivos o notas de voz. Arriba, llamar o
/// escribir por WhatsApp al spa (o al cliente, para el personal).
class ConversationPage extends StatefulWidget {
  const ConversationPage({super.key, required this.conversationId, this.conversation});

  final String conversationId;

  /// La que ya se tenía de la lista; si no, se carga.
  final Conversation? conversation;

  static Future<void> open(BuildContext context, String id, {Conversation? conversation}) =>
      Navigator.of(context, rootNavigator: true).push(
        MaterialPageRoute<void>(
          settings: RouteSettings(name: '/messages/$id'),
          builder: (_) => ConversationPage(conversationId: id, conversation: conversation),
        ),
      );

  @override
  State<ConversationPage> createState() => _ConversationPageState();
}

class _ConversationPageState extends State<ConversationPage> {
  late final _deps = AppDeps.of(context);
  late Conversation? _conversation = widget.conversation;
  final _messages = <ChatMessage>[];
  final _text = TextEditingController();
  final _scroll = ScrollController();
  final _subscriptions = <StreamSubscription<Object?>>[];
  String? _error;
  var _loading = true;
  var _loadingOlder = false;
  var _hasOlder = true;
  var _sending = false;

  AudioRecorder? _recorder;
  DateTime? _recordingSince;
  Timer? _recordingTick;

  String get _id => widget.conversationId;

  @override
  void initState() {
    super.initState();
    _scroll.addListener(_onScroll);
    _text.addListener(() => setState(() {}));
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _deps.push.activeConversation = _id;
      _subscriptions
        ..add(_deps.live.messages.where((m) => m.conversationId == _id).listen(_received))
        ..add(_deps.live.resync.listen((_) => _load()));
      _load();
    });
  }

  @override
  void dispose() {
    if (_deps.push.activeConversation == _id) _deps.push.activeConversation = null;
    for (final s in _subscriptions) {
      unawaited(s.cancel());
    }
    _recordingTick?.cancel();
    unawaited(_recorder?.dispose());
    _text.dispose();
    _scroll.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final results = await Future.wait([_deps.chatApi.conversation(_id), _deps.chatApi.messages(_id)]);
      if (!mounted) return;
      setState(() {
        _conversation = results[0] as Conversation;
        final latest = results[1] as List<ChatMessage>;
        _merge(latest);
        _hasOlder = _messages.length >= 40;
        _loading = false;
        _error = null;
      });
      unawaited(_deps.live.markConversationRead(_id));
    } on ApiException catch (e) {
      if (mounted) {
        setState(() {
          _error = errorMessage(e);
          _loading = false;
        });
      }
    }
  }

  void _merge(List<ChatMessage> incoming) {
    final known = {for (final m in _messages) m.id};
    _messages
      ..addAll(incoming.where((m) => !known.contains(m.id)))
      ..sort((a, b) => a.createdAt.compareTo(b.createdAt));
  }

  void _received(ChatMessage message) {
    if (!mounted) return;
    setState(() => _merge([message]));
    if (message.sender?.id != currentUser(context)?.id) unawaited(_deps.live.markConversationRead(_id));
  }

  /// La lista va al revés: el final (arriba) son los más viejos.
  void _onScroll() {
    if (_loadingOlder || !_hasOlder || _messages.isEmpty) return;
    if (_scroll.position.pixels > _scroll.position.maxScrollExtent - 300) unawaited(_loadOlder());
  }

  Future<void> _loadOlder() async {
    setState(() => _loadingOlder = true);
    try {
      final older = await _deps.chatApi.messages(_id, before: _messages.first.id);
      if (!mounted) return;
      setState(() {
        _merge(older);
        _hasOlder = older.length >= 40;
      });
    } on ApiException catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _loadingOlder = false);
    }
  }

  Future<void> _send(Future<ChatMessage> Function() send) async {
    setState(() => _sending = true);
    try {
      final message = await send();
      if (!mounted) return;
      setState(() => _merge([message]));
      if (_scroll.hasClients) {
        unawaited(_scroll.animateTo(0, duration: const Duration(milliseconds: 200), curve: Curves.easeOut));
      }
    } on ApiException catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  Future<void> _sendText() async {
    final text = _text.text.trim();
    if (text.isEmpty) return;
    _text.clear();
    await _send(() => _deps.chatApi.sendText(_id, text));
  }

  Future<void> _sendFile(MessageKind kind, Uint8List bytes, String filename, {Duration? duration}) async {
    if (bytes.length > 15 * 1024 * 1024) {
      showMessage(context, 'El archivo pesa más de 15 MB.');
      return;
    }
    final caption = kind == MessageKind.audio ? '' : _text.text.trim();
    if (caption.isNotEmpty) _text.clear();
    await _send(
      () => _deps.chatApi.sendFile(
        _id,
        kind: kind,
        bytes: bytes,
        filename: filename,
        caption: caption,
        duration: duration,
      ),
    );
  }

  static bool get _hasCamera => !kIsWeb && (Platform.isAndroid || Platform.isIOS);

  Future<void> _attach() async {
    final choice = await showModalBottomSheet<String>(
      context: context,
      showDragHandle: true,
      builder: (context) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.photo_outlined),
              title: const Text('Foto de la galería'),
              onTap: () => Navigator.pop(context, 'gallery'),
            ),
            if (_hasCamera)
              ListTile(
                leading: const Icon(Icons.photo_camera_outlined),
                title: const Text('Tomar foto'),
                onTap: () => Navigator.pop(context, 'camera'),
              ),
            ListTile(
              leading: const Icon(Icons.attach_file),
              title: const Text('Archivo'),
              subtitle: const Text('PDF, documentos, fotos o videos de hasta 15 MB'),
              onTap: () => Navigator.pop(context, 'file'),
            ),
          ],
        ),
      ),
    );
    if (!mounted || choice == null) return;

    if (choice == 'file') {
      final files = await FilePicker.pickFiles();
      if (files.isEmpty || !mounted) return;
      final file = files.first;
      final kind = const ['jpg', 'jpeg', 'png', 'webp', 'gif', 'heic'].contains(file.extension?.toLowerCase())
          ? MessageKind.image
          : MessageKind.file;
      await _sendFile(kind, await file.readAsBytes(), file.name);
      return;
    }
    final photo = await ImagePicker().pickImage(
      source: choice == 'camera' ? ImageSource.camera : ImageSource.gallery,
      maxWidth: 2048,
      maxHeight: 2048,
      imageQuality: 85,
    );
    if (photo == null || !mounted) return;
    await _sendFile(MessageKind.image, await photo.readAsBytes(), photo.name);
  }

  Future<void> _startRecording() async {
    final recorder = _recorder ??= AudioRecorder();
    if (!await recorder.hasPermission()) {
      if (mounted) showMessage(context, 'Permite el micrófono para grabar notas de voz.');
      return;
    }
    var encoder = AudioEncoder.aacLc;
    for (final candidate in const [AudioEncoder.aacLc, AudioEncoder.opus, AudioEncoder.wav]) {
      if (await recorder.isEncoderSupported(candidate)) {
        encoder = candidate;
        break;
      }
    }
    final extension = switch (encoder) {
      AudioEncoder.opus => 'ogg',
      AudioEncoder.wav => 'wav',
      _ => 'm4a',
    };
    final dir = await getTemporaryDirectory();
    await recorder.start(
      RecordConfig(encoder: encoder, numChannels: 1, bitRate: 64000),
      path: '${dir.path}/nota-${DateTime.now().millisecondsSinceEpoch}.$extension',
    );
    if (!mounted) return;
    setState(() => _recordingSince = DateTime.now());
    _recordingTick = Timer.periodic(const Duration(seconds: 1), (_) {
      if (!mounted) return;
      setState(() {});
      // Las notas de voz van hasta 5 minutos.
      if (DateTime.now().difference(_recordingSince!) > const Duration(minutes: 5)) {
        unawaited(_stopRecording(send: true));
      }
    });
  }

  Future<void> _stopRecording({required bool send}) async {
    final since = _recordingSince;
    _recordingTick?.cancel();
    setState(() => _recordingSince = null);
    if (!send) {
      await _recorder?.cancel();
      return;
    }
    final path = await _recorder?.stop();
    if (path == null || since == null || !mounted) return;
    final duration = DateTime.now().difference(since);
    if (duration < const Duration(seconds: 1)) return;
    final file = File(path);
    final bytes = await file.readAsBytes();
    unawaited(file.delete().catchError((_) => file));
    await _sendFile(MessageKind.audio, bytes, path.split(Platform.pathSeparator).last, duration: duration);
  }

  String _subtitle(Conversation c) => switch (c.kind) {
    ConversationKind.customer when c.isWithSpa => 'Te responde el equipo del spa',
    ConversationKind.customer => ['Cliente', if (c.customer?.phone case final p? when p.isNotEmpty) p].join(' · '),
    ConversationKind.group => '${c.members.length} miembros',
    ConversationKind.direct =>
      c.members.where((m) => m.id != currentUser(context)?.id).map((m) => m.role).firstOrNull ?? '',
  };

  Widget? _contact(Conversation c) {
    if (c.isWithSpa) {
      final config = _deps.live.config.value;
      if (config.contactPhone.isEmpty && config.contactWhatsApp.isEmpty) return null;
      return ContactButtons(phone: config.contactPhone, whatsApp: config.contactWhatsApp);
    }
    if (c.kind == ConversationKind.customer && (c.customer?.phone ?? '').isNotEmpty) {
      return ContactButtons(phone: c.customer!.phone);
    }
    if (c.kind == ConversationKind.direct) {
      final other = c.members.where((m) => m.id != currentUser(context)?.id).firstOrNull;
      if (other != null && other.phone.isNotEmpty) return ContactButtons(phone: other.phone);
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final c = _conversation;
    final text = Theme.of(context).textTheme;
    return Scaffold(
      appBar: AppBar(
        titleSpacing: 0,
        title: c == null
            ? const Text('Mensajes')
            : Row(
                spacing: 12,
                children: [
                  ParticipantAvatar(name: c.title, avatar: c.avatar, size: 36, spa: c.isWithSpa),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(c.title, overflow: TextOverflow.ellipsis),
                        if (_subtitle(c).isNotEmpty)
                          Text(_subtitle(c), style: text.bodySmall, overflow: TextOverflow.ellipsis),
                      ],
                    ),
                  ),
                ],
              ),
        actions: [
          if (c != null) ?_contact(c),
          if (c?.kind == ConversationKind.group)
            IconButton(
              tooltip: 'Información del grupo',
              icon: const Icon(Icons.info_outline),
              onPressed: () async {
                final updated = await GroupInfoPage.open(context, c!);
                if (!context.mounted) return;
                if (updated == null) {
                  Navigator.of(context).pop();
                } else {
                  setState(() => _conversation = updated);
                }
              },
            ),
          const SizedBox(width: 8),
        ],
      ),
      body: Column(
        children: [
          if (_error != null) Padding(padding: const EdgeInsets.all(16), child: MessageBanner(_error!)),
          Expanded(child: _loading ? const Center(child: CircularProgressIndicator()) : _list()),
          _composer(context),
        ],
      ),
    );
  }

  Widget _list() {
    if (_messages.isEmpty) {
      return EmptyView(
        icon: Icons.chat_bubble_outline,
        message: _conversation?.isWithSpa ?? false
            ? 'Escríbenos: te responde el equipo del spa.'
            : 'Todavía no hay mensajes.',
      );
    }
    final me = currentUser(context)?.id;
    final reversed = _messages.reversed.toList();
    return ListView.builder(
      controller: _scroll,
      reverse: true,
      padding: const EdgeInsets.fromLTRB(12, 8, 12, 8),
      itemCount: reversed.length + (_loadingOlder ? 1 : 0),
      itemBuilder: (context, i) {
        if (i == reversed.length) {
          return const Padding(
            padding: EdgeInsets.all(16),
            child: Center(child: CircularProgressIndicator()),
          );
        }
        final message = reversed[i];
        final previous = i + 1 < reversed.length ? reversed[i + 1] : null;
        final sameSender =
            previous != null &&
            previous.kind != MessageKind.system &&
            previous.sender?.id == message.sender?.id &&
            message.createdAt.difference(previous.createdAt) < const Duration(minutes: 5);
        return Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 760),
            child: MessageBubble(message: message, mine: message.sender?.id == me, showSender: !sameSender),
          ),
        );
      },
    );
  }

  Widget _composer(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final since = _recordingSince;
    return Material(
      color: scheme.surfaceContainer,
      child: SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(8, 8, 8, 8),
          child: since != null
              ? Row(
                  children: [
                    IconButton(
                      tooltip: 'Descartar',
                      icon: const Icon(Icons.delete_outline),
                      onPressed: () => _stopRecording(send: false),
                    ),
                    Icon(Icons.fiber_manual_record, color: scheme.error, size: 16),
                    const SizedBox(width: 8),
                    Expanded(child: Text('Grabando ${formatClockDuration(DateTime.now().difference(since))}')),
                    IconButton.filled(
                      tooltip: 'Enviar nota de voz',
                      icon: const Icon(Icons.send),
                      onPressed: () => _stopRecording(send: true),
                    ),
                  ],
                )
              : Row(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    IconButton(
                      tooltip: 'Adjuntar',
                      icon: const Icon(Icons.add_circle_outline),
                      onPressed: _sending ? null : _attach,
                    ),
                    Expanded(
                      child: TextField(
                        controller: _text,
                        minLines: 1,
                        maxLines: 5,
                        maxLength: 4000,
                        textCapitalization: TextCapitalization.sentences,
                        decoration: const InputDecoration(
                          hintText: 'Escribe un mensaje',
                          counterText: '',
                          isDense: true,
                          border: OutlineInputBorder(borderRadius: BorderRadius.all(Radius.circular(24))),
                        ),
                        onSubmitted: (_) => _sendText(),
                      ),
                    ),
                    const SizedBox(width: 4),
                    if (_sending)
                      const Padding(
                        padding: EdgeInsets.all(12),
                        child: SizedBox.square(dimension: 24, child: CircularProgressIndicator(strokeWidth: 2)),
                      )
                    else if (_text.text.trim().isEmpty)
                      IconButton(tooltip: 'Nota de voz', icon: const Icon(Icons.mic_none), onPressed: _startRecording)
                    else
                      IconButton.filled(tooltip: 'Enviar', icon: const Icon(Icons.send), onPressed: _sendText),
                  ],
                ),
        ),
      ),
    );
  }
}
