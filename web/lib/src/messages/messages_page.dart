import 'dart:async';
import 'dart:js_interop';
import 'dart:typed_data';

import 'package:client/client.dart';
import 'package:shared/shared.dart';
import 'package:web/web.dart' as web;

import '../components/message_banner.dart';
import '../components/snack_bar.dart';
import '../core/page.dart';
import '../inbox/inbox.dart';

/// `/messages` (la lista) y `/messages/{id}` (una conversación).
void initMessagesPages() {
  if (query('#conversations') case final root?) unawaited(_ConversationList(root).start());
  if (query('#chat') case final root?) unawaited(_Chat(root).start());
}

final class _ConversationList {
  _ConversationList(this.root) : _error = MessageBanner.byId('conversations-error');

  final web.Element root;
  final MessageBanner _error;
  late final _userId = root.getAttribute('data-user') ?? '';

  Future<void> start() async {
    query('#conversations-spa', root)!.onClick.listen((e) async {
      e.preventDefault();
      try {
        go('/messages/${(await chatApi.spa()).id}');
      } on ApiException catch (e) {
        _error.message = ApiErrors.of(e);
      }
    });
    await _load();
    unawaited(LiveInbox(userId: _userId, onMessage: (_) => _load(), onResync: _load).start());
  }

  Future<void> _load() async {
    try {
      final conversations = await chatApi.conversations();
      _error.message = null;
      _render(conversations);
    } on ApiException catch (e) {
      _error.message = ApiErrors.of(e);
    } finally {
      query('#conversations-loading', root)?.remove();
    }
  }

  void _render(List<Conversation> conversations) {
    query('#conversations-spa', root)!.toggleAttribute('hidden', conversations.any((c) => c.isWithSpa));
    final list = query('#conversations-list', root)!..textContent = '';
    for (final c in conversations) {
      final last = c.lastMessage;
      final who = switch (last?.sender) {
        final s? when s.id == _userId => 'Tú: ',
        final s? when c.kind != ConversationKind.direct => '${s.name}: ',
        _ => '',
      };
      final tile = (web.document.createElement('a') as web.HTMLAnchorElement)
        ..className = 'card conversation-tile${c.unread > 0 ? ' conversation-tile--unread' : ''}'
        ..href = '/messages/${c.id}';
      final avatarBox = element('span', className: 'conversation-tile__avatar');
      if (c.isWithSpa) {
        avatarBox.append(query('#conversations-spa .brand-mark', root)!.cloneNode(true));
      } else if (c.kind == ConversationKind.group) {
        avatarBox.append(element('span', className: 'group-avatar', text: initialsOf(c.title)));
      } else {
        avatarBox.append(avatar(c.title, c.avatar));
      }
      final text = element('span', className: 'conversation-tile__text')
        ..append(element('span', className: 'text-title-medium', text: c.title))
        ..append(
          element(
            'span',
            className: 'text-body-small text-variant conversation-tile__preview',
            text: last == null ? 'Sin mensajes' : '$who${last.preview}',
          ),
        );
      final meta = element('span', className: 'conversation-tile__meta');
      if (c.lastMessageAt case final at?) {
        meta.append(element('span', className: 'text-body-small', text: shortTime(at)));
      }
      if (c.unread > 0) meta.append(element('span', className: 'unread-badge', text: '${c.unread}'));
      tile
        ..append(avatarBox)
        ..append(text)
        ..append(meta);
      list.append(tile);
    }
  }
}

final class _Chat {
  _Chat(this.root) : _error = MessageBanner.byId('chat-error');

  final web.Element root;
  final MessageBanner _error;
  late final _id = root.getAttribute('data-conversation') ?? '';
  late final _userId = root.getAttribute('data-user') ?? '';
  late final _list = query('#chat-messages', root)!;
  late final _text = query('#chat-text', root)! as web.HTMLTextAreaElement;
  late final _file = query('#chat-file', root)! as web.HTMLInputElement;
  late final _send = query('#chat-send', root)!;
  late final _record = query('#chat-record', root)!;

  final _messages = <String, ChatMessage>{};
  var _hasOlder = true;
  var _loadingOlder = false;
  var _sending = false;

  web.MediaRecorder? _recorder;
  final _chunks = <web.Blob>[];
  DateTime? _recordingSince;
  Timer? _tick;
  var _discard = false;

  Future<void> start() async {
    _text.onInput.listen((_) {
      _syncButtons();
      _text.style.height = 'auto';
      _text.style.height = '${_text.scrollHeight}px';
    });
    _text.onKeyDown.listen((e) {
      if (e.key == 'Enter' && !e.shiftKey) {
        e.preventDefault();
        unawaited(_sendText());
      }
    });
    query('#chat-composer', root)!.onSubmit.listen((e) {
      e.preventDefault();
      unawaited(_sendText());
    });
    query('#chat-attach', root)!.onClick.listen((_) => _file.click());
    _file.onChange.listen((_) => _sendPicked());
    _record.onClick.listen((_) => _recordingSince == null ? _startRecording() : _stopRecording());
    query('#chat-cancel-record', root)!.onClick.listen((_) => _stopRecording(discard: true));
    _list.onScroll.listen((_) {
      if (_list.scrollTop < 200) unawaited(_loadOlder());
    });

    await _load();
    unawaited(
      LiveInbox(
        userId: _userId,
        onMessage: (m) {
          if (m.conversationId != _id) return;
          _add([m]);
          if (m.sender?.id != _userId) unawaited(chatApi.markRead(_id).catchError((Object _) {}));
        },
        onResync: _load,
      ).start(),
    );
  }

  Future<void> _load() async {
    try {
      final (conversation, messages) = (await chatApi.conversation(_id), await chatApi.messages(_id));
      _header(conversation);
      _hasOlder = messages.length >= 40;
      _add(messages);
      _error.message = null;
      unawaited(chatApi.markRead(_id).catchError((Object _) {}));
    } on ApiException catch (e) {
      _error.message = ApiErrors.of(e);
    } finally {
      query('#chat-loading', root)?.remove();
      if (_messages.isEmpty && query('.chat__empty', _list) == null) {
        _list.append(
          element('p', className: 'text-body-large text-variant chat__empty', text: 'Todavía no hay mensajes.'),
        );
      }
    }
  }

  void _header(Conversation c) {
    web.document.title = '${c.title} · Mensajes';
    query('#chat-title', root)!.textContent = c.title;
    query('#chat-subtitle', root)!.textContent = switch (c.kind) {
      ConversationKind.customer when c.isWithSpa => 'Te responde el equipo del spa',
      ConversationKind.customer => 'Cliente',
      ConversationKind.group => '${c.members.length} miembros',
      ConversationKind.direct => '',
    };
    final avatarBox = query('#chat-avatar', root)!..textContent = '';
    if (c.isWithSpa) {
      final brand = query('.app-drawer__brand .brand-mark');
      if (brand != null) avatarBox.append(brand.cloneNode(true));
      unawaited(_contactButtons());
    } else {
      avatarBox.append(avatar(c.title, c.avatar, size: 36));
    }
  }

  Future<void> _contactButtons() async {
    final config = await notificationsApi.config();
    final call = query('#chat-call', root)! as web.HTMLAnchorElement;
    final whatsApp = query('#chat-whatsapp', root)! as web.HTMLAnchorElement;
    if (config.contactPhone.isNotEmpty) {
      call
        ..href = ContactLinks.call(config.contactPhone).toString()
        ..removeAttribute('hidden');
    }
    final number = config.contactWhatsApp.isNotEmpty ? config.contactWhatsApp : config.contactPhone;
    if (number.isNotEmpty) {
      whatsApp
        ..href = ContactLinks.whatsApp(number).toString()
        ..removeAttribute('hidden');
    }
  }

  Future<void> _loadOlder() async {
    if (!_hasOlder || _loadingOlder || _messages.isEmpty) return;
    _loadingOlder = true;
    try {
      final oldest = _sorted().first.id;
      final older = await chatApi.messages(_id, before: oldest);
      _hasOlder = older.length >= 40;
      final before = _list.scrollHeight;
      _add(older, scroll: false);
      _list.scrollTop += _list.scrollHeight - before;
    } on ApiException catch (e) {
      showSnackBar(ApiErrors.of(e));
    } finally {
      _loadingOlder = false;
    }
  }

  List<ChatMessage> _sorted() => _messages.values.toList()..sort((a, b) => a.createdAt.compareTo(b.createdAt));

  void _add(List<ChatMessage> incoming, {bool scroll = true}) {
    final atBottom = _list.scrollHeight - _list.scrollTop - _list.clientHeight < 80;
    for (final m in incoming) {
      _messages[m.id] = m;
    }
    _list.textContent = '';
    ChatMessage? previous;
    for (final m in _sorted()) {
      _list.append(_bubble(m, previous));
      previous = m;
    }
    if (scroll && (atBottom || incoming.any((m) => m.sender?.id == _userId) || incoming.length > 1)) {
      _list.scrollTop = _list.scrollHeight.toDouble();
    }
  }

  web.HTMLElement _bubble(ChatMessage m, ChatMessage? previous) {
    if (m.kind == MessageKind.system) return element('p', className: 'system-message', text: m.body);
    final mine = m.sender?.id == _userId;
    final first =
        previous == null ||
        previous.kind == MessageKind.system ||
        previous.sender?.id != m.sender?.id ||
        m.createdAt.difference(previous.createdAt) > const Duration(minutes: 5);
    final row = element(
      'div',
      className: 'bubble-row${mine ? ' bubble-row--mine' : ''}${first ? ' bubble-row--first' : ''}',
    );
    final sender = m.sender;
    if (!mine) {
      final box = element('span', className: 'bubble-row__avatar');
      if (first && sender != null) box.append(avatar(sender.name, sender.avatar, size: 32));
      row.append(box);
    }
    final bubble = element('div', className: 'bubble');
    if (!mine && first && sender != null) {
      final name = element('span', className: 'bubble__sender', text: sender.name);
      if (sender.role.isNotEmpty) name.append(element('span', className: 'bubble__role', text: ' · ${sender.role}'));
      bubble.append(name);
    }
    if (m.attachment case final a?) {
      final url = chatApi.resolve(a.url).toString();
      switch (m.kind) {
        case MessageKind.image:
          final img = web.document.createElement('img') as web.HTMLImageElement
            ..className = 'bubble__image'
            ..alt = a.name
            ..src = url;
          img.onClick.listen((_) => web.window.open(url, '_blank'));
          bubble.append(img);
        case MessageKind.audio:
          final audio = web.document.createElement('audio') as web.HTMLAudioElement
            ..className = 'bubble__audio'
            ..controls = true
            ..preload = 'metadata'
            ..src = url;
          bubble.append(audio);
        default:
          final link = (web.document.createElement('a') as web.HTMLAnchorElement)
            ..className = 'bubble__file'
            ..href = '$url?download=1';
          if (iconFrom('file') case final icon?) link.append(icon);
          link
            ..append(element('span', text: a.name))
            ..append(element('span', className: 'text-body-small text-variant', text: a.sizeLabel));
          bubble.append(link);
      }
    }
    if (m.body.isNotEmpty) bubble.append(element('p', className: 'bubble__body', text: m.body));
    bubble.append(element('span', className: 'bubble__time', text: shortTime(m.createdAt)));
    row.append(bubble);
    return row;
  }

  void _syncButtons() {
    final recording = _recordingSince != null;
    final hasText = _text.value.trim().isNotEmpty;
    _send.toggleAttribute('hidden', recording || !hasText);
    _record.toggleAttribute('hidden', !recording && hasText);
    _text.toggleAttribute('hidden', recording);
    query('#chat-attach', root)!.toggleAttribute('hidden', recording);
    query('#chat-recording', root)!.toggleAttribute('hidden', !recording);
    query('#chat-cancel-record', root)!.toggleAttribute('hidden', !recording);
    _record.setAttribute('aria-label', recording ? 'Enviar nota de voz' : 'Grabar nota de voz');
    _record.textContent = '';
    if (iconFrom(recording ? 'send' : 'mic') case final icon?) _record.append(icon);
  }

  Future<void> _deliver(Future<ChatMessage> Function() send) async {
    if (_sending) return;
    _sending = true;
    try {
      query('.chat__empty', _list)?.remove();
      _add([await send()]);
    } on ApiException catch (e) {
      showSnackBar(ApiErrors.of(e));
    } finally {
      _sending = false;
    }
  }

  Future<void> _sendText() async {
    final text = _text.value.trim();
    if (text.isEmpty) return;
    _text.value = '';
    _syncButtons();
    await _deliver(() => chatApi.sendText(_id, text));
  }

  Future<void> _sendPicked() async {
    final file = _file.files?.item(0);
    _file.value = '';
    if (file == null) return;
    if (file.size > 15 * 1024 * 1024) {
      showSnackBar('El archivo pesa más de 15 MB.');
      return;
    }
    final bytes = (await file.arrayBuffer().toDart).toDart.asUint8List();
    final kind = file.type.startsWith('image/') ? MessageKind.image : MessageKind.file;
    final caption = _text.value.trim();
    _text.value = '';
    _syncButtons();
    await _deliver(() => chatApi.sendFile(_id, kind: kind, bytes: bytes, filename: file.name, caption: caption));
  }

  Future<void> _startRecording() async {
    final devices = web.window.navigator.mediaDevices;
    web.MediaStream stream;
    try {
      stream = await devices.getUserMedia(web.MediaStreamConstraints(audio: true.toJS)).toDart;
    } on Object {
      showSnackBar('Permite el micrófono para grabar notas de voz.');
      return;
    }
    final type = [
      'audio/webm;codecs=opus',
      'audio/ogg;codecs=opus',
      'audio/mp4',
    ].where((t) => web.MediaRecorder.isTypeSupported(t)).firstOrNull;
    final recorder = _recorder = type == null
        ? web.MediaRecorder(stream)
        : web.MediaRecorder(stream, web.MediaRecorderOptions(mimeType: type));
    _chunks.clear();
    _discard = false;
    recorder.ondataavailable = ((web.BlobEvent e) => _chunks.add(e.data)).toJS;
    recorder.onstop = ((web.Event _) {
      stream.getTracks().toDart.forEach((t) => t.stop());
      unawaited(_recorded(recorder.mimeType));
    }).toJS;
    recorder.start();
    _recordingSince = DateTime.now();
    _syncButtons();
    _tick = Timer.periodic(const Duration(seconds: 1), (_) => _showElapsed());
    _showElapsed();
  }

  void _showElapsed() {
    final since = _recordingSince;
    if (since == null) return;
    final d = DateTime.now().difference(since);
    query('#chat-recording', root)!.textContent =
        'Grabando ${d.inMinutes}:${(d.inSeconds % 60).toString().padLeft(2, '0')}';
    if (d > const Duration(minutes: 5)) _stopRecording();
  }

  Duration _elapsed = Duration.zero;

  void _stopRecording({bool discard = false}) {
    final since = _recordingSince;
    if (since == null) return;
    _elapsed = DateTime.now().difference(since);
    _discard = discard;
    _tick?.cancel();
    _recordingSince = null;
    _syncButtons();
    _recorder?.stop();
  }

  Future<void> _recorded(String mime) async {
    if (_discard || _elapsed < const Duration(seconds: 1) || _chunks.isEmpty) return;
    final blob = web.Blob(_chunks.toJS, web.BlobPropertyBag(type: mime));
    final bytes = Uint8List.view((await blob.arrayBuffer().toDart).toDart);
    final extension = mime.contains('mp4') ? 'm4a' : (mime.contains('ogg') ? 'ogg' : 'webm');
    final duration = _elapsed;
    await _deliver(
      () => chatApi.sendFile(
        _id,
        kind: MessageKind.audio,
        bytes: bytes,
        filename: 'nota-${DateTime.now().millisecondsSinceEpoch}.$extension',
        duration: duration,
      ),
    );
  }
}
