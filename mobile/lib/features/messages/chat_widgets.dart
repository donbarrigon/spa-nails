import 'dart:async';
import 'dart:io';

import 'package:audioplayers/audioplayers.dart';
import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:open_filex/open_filex.dart';
import 'package:path_provider/path_provider.dart';
import 'package:shared/shared.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../components/brand_mark.dart';
import '../../components/user_avatar.dart';
import '../../core/api.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart';

/// La foto de alguien del chat; el spa va con su logo.
class ParticipantAvatar extends StatelessWidget {
  const ParticipantAvatar({super.key, required this.name, this.avatar = '', this.size = 40, this.spa = false});

  final String name;
  final String avatar;
  final double size;

  /// La conversación del cliente con el spa: el logo del local.
  final bool spa;

  @override
  Widget build(BuildContext context) =>
      spa ? BrandMark(size: size) : UserAvatar(name: name, imageUrl: backendUrl(avatar), size: size);
}

/// Hora corta de un mensaje: `9:30 a. m.`, o `lun 4 ene` si no es de hoy.
String messageTime(DateTime utc) {
  final local = toLocal(utc);
  final now = toLocal(DateTime.now());
  if (local.year == now.year && local.month == now.month && local.day == now.day) return formatClock(utc);
  return formatLongDay(utc);
}

/// Contador de no leídos.
class UnreadBadge extends StatelessWidget {
  const UnreadBadge(this.count, {super.key});

  final int count;

  @override
  Widget build(BuildContext context) {
    if (count <= 0) return const SizedBox.shrink();
    final scheme = Theme.of(context).colorScheme;
    return Container(
      constraints: const BoxConstraints(minWidth: 22),
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
      decoration: BoxDecoration(color: scheme.primary, borderRadius: BorderRadius.circular(11)),
      child: Text(
        count > 99 ? '99+' : '$count',
        textAlign: TextAlign.center,
        style: TextStyle(color: scheme.onPrimary, fontSize: 12, fontWeight: FontWeight.w600),
      ),
    );
  }
}

/// Botones de llamar y escribir por WhatsApp a [phone].
class ContactButtons extends StatelessWidget {
  const ContactButtons({super.key, required this.phone, this.whatsApp});

  final String phone;

  /// El de WhatsApp si es otro; `null` = el mismo [phone].
  final String? whatsApp;

  Future<void> _open(BuildContext context, Uri uri) async {
    final ok = await launchUrl(uri, mode: LaunchMode.externalApplication);
    if (!ok && context.mounted) {
      showMessage(context, 'No se pudo abrir ${uri.scheme == 'tel' ? 'el teléfono' : 'WhatsApp'}.');
    }
  }

  @override
  Widget build(BuildContext context) {
    final whatsApp = this.whatsApp ?? phone;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (phone.isNotEmpty)
          IconButton(
            tooltip: 'Llamar',
            icon: const Icon(Icons.call_outlined),
            onPressed: () => _open(context, ContactLinks.call(phone)),
          ),
        if (whatsApp.isNotEmpty)
          IconButton(
            tooltip: 'WhatsApp',
            icon: const Icon(Icons.chat_outlined),
            onPressed: () => _open(context, ContactLinks.whatsApp(whatsApp)),
          ),
      ],
    );
  }
}

/// Un mensaje: a la derecha los propios; a la izquierda los de los demás,
/// con su foto, nombre y rol. Los del sistema van al centro.
class MessageBubble extends StatelessWidget {
  const MessageBubble({super.key, required this.message, required this.mine, this.showSender = true});

  final ChatMessage message;
  final bool mine;

  /// El nombre y la foto solo en el primero de varios seguidos.
  final bool showSender;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;

    if (message.kind == MessageKind.system) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: Center(
          child: Text(message.body, style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant)),
        ),
      );
    }

    final sender = message.sender;
    final bubble = Container(
      constraints: const BoxConstraints(maxWidth: 420),
      padding: const EdgeInsets.fromLTRB(12, 8, 12, 6),
      decoration: BoxDecoration(
        color: mine ? scheme.primaryContainer : scheme.surfaceContainerHigh,
        borderRadius: BorderRadius.only(
          topLeft: const Radius.circular(16),
          topRight: const Radius.circular(16),
          bottomLeft: Radius.circular(mine ? 16 : 4),
          bottomRight: Radius.circular(mine ? 4 : 16),
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 4,
        children: [
          if (!mine && showSender && sender != null)
            Text.rich(
              TextSpan(
                children: [
                  TextSpan(
                    text: sender.name,
                    style: text.labelLarge?.copyWith(color: scheme.primary),
                  ),
                  if (sender.role.isNotEmpty)
                    TextSpan(
                      text: ' · ${sender.role}',
                      style: text.labelSmall?.copyWith(color: scheme.onSurfaceVariant),
                    ),
                ],
              ),
            ),
          if (message.attachment case final attachment?)
            switch (message.kind) {
              MessageKind.image => ChatImage(attachment),
              MessageKind.audio => VoiceNote(attachment),
              _ => FileTile(attachment),
            },
          if (message.body.isNotEmpty) SelectableText(message.body, style: text.bodyLarge),
          Align(
            alignment: Alignment.bottomRight,
            child: Text(
              messageTime(message.createdAt),
              style: text.labelSmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
          ),
        ],
      ),
    );

    return Padding(
      padding: EdgeInsets.only(top: showSender ? 8 : 2),
      child: Row(
        mainAxisAlignment: mine ? MainAxisAlignment.end : MainAxisAlignment.start,
        crossAxisAlignment: CrossAxisAlignment.end,
        spacing: 8,
        children: [
          if (!mine)
            SizedBox(
              width: 32,
              child: showSender && sender != null
                  ? ParticipantAvatar(name: sender.name, avatar: sender.avatar, size: 32)
                  : null,
            ),
          Flexible(child: bubble),
        ],
      ),
    );
  }
}

/// Una foto del chat; al tocarla se ve en grande.
class ChatImage extends StatelessWidget {
  const ChatImage(this.attachment, {super.key});

  final ChatAttachment attachment;

  @override
  Widget build(BuildContext context) {
    final deps = AppDeps.of(context);
    final image = Image.network(
      deps.chatApi.resolve(attachment.url).toString(),
      headers: deps.api.sessionHeaders,
      fit: BoxFit.cover,
      errorBuilder: (_, _, _) => const SizedBox(height: 120, child: Center(child: Icon(Icons.broken_image_outlined))),
      loadingBuilder: (context, child, progress) => progress == null
          ? child
          : const SizedBox(height: 180, width: 240, child: Center(child: CircularProgressIndicator())),
    );
    return GestureDetector(
      onTap: () => Navigator.of(context, rootNavigator: true).push(
        MaterialPageRoute<void>(
          fullscreenDialog: true,
          builder: (_) => Scaffold(
            backgroundColor: Colors.black,
            appBar: AppBar(backgroundColor: Colors.black, foregroundColor: Colors.white, title: Text(attachment.name)),
            body: Center(
              child: InteractiveViewer(
                child: Image.network(deps.chatApi.resolve(attachment.url).toString(), headers: deps.api.sessionHeaders),
              ),
            ),
          ),
        ),
      ),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(12),
        child: ConstrainedBox(constraints: const BoxConstraints(maxHeight: 280, maxWidth: 360), child: image),
      ),
    );
  }
}

/// Descarga un archivo del chat a la carpeta temporal (una vez) y responde
/// su ruta.
Future<File> downloadAttachment(BuildContext context, ChatAttachment attachment) async {
  final deps = AppDeps.of(context);
  final dir = await getTemporaryDirectory();
  final id = Uri.parse(attachment.url).pathSegments.reversed.skip(1).first;
  final safe = attachment.name.replaceAll(RegExp(r'[^\w.\- ]'), '_');
  final file = File('${dir.path}/chat-$id-$safe');
  if (await file.exists() && await file.length() == attachment.size) return file;
  return file.writeAsBytes(await deps.api.download(attachment.url));
}

/// Un archivo: nombre, tamaño y tocar para abrirlo.
class FileTile extends StatefulWidget {
  const FileTile(this.attachment, {super.key});

  final ChatAttachment attachment;

  @override
  State<FileTile> createState() => _FileTileState();
}

class _FileTileState extends State<FileTile> {
  var _opening = false;

  Future<void> _open() async {
    setState(() => _opening = true);
    try {
      final file = await downloadAttachment(context, widget.attachment);
      final result = await OpenFilex.open(file.path);
      if (result.type != ResultType.done && mounted) {
        showMessage(context, 'No hay una app para abrir este archivo. Quedó en ${file.path}');
      }
    } on ApiException catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _opening = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return InkWell(
      onTap: _opening ? null : _open,
      borderRadius: BorderRadius.circular(8),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          spacing: 8,
          children: [
            _opening
                ? const SizedBox.square(dimension: 24, child: CircularProgressIndicator(strokeWidth: 2))
                : const Icon(Icons.insert_drive_file_outlined),
            Flexible(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(widget.attachment.name, style: text.bodyMedium, overflow: TextOverflow.ellipsis),
                  Text(widget.attachment.sizeLabel, style: text.labelSmall),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// `1:05` de una duración.
String formatClockDuration(Duration d) => '${d.inMinutes}:${(d.inSeconds % 60).toString().padLeft(2, '0')}';

/// Una nota de voz: reproducir, pausar y el avance.
class VoiceNote extends StatefulWidget {
  const VoiceNote(this.attachment, {super.key});

  final ChatAttachment attachment;

  @override
  State<VoiceNote> createState() => _VoiceNoteState();
}

class _VoiceNoteState extends State<VoiceNote> {
  AudioPlayer? _player;
  final _subscriptions = <StreamSubscription<Object?>>[];
  var _state = PlayerState.stopped;
  var _position = Duration.zero;
  late var _duration = widget.attachment.duration;
  var _loading = false;

  @override
  void dispose() {
    for (final s in _subscriptions) {
      unawaited(s.cancel());
    }
    unawaited(_player?.dispose());
    super.dispose();
  }

  Future<void> _toggle() async {
    final player = _player;
    if (player != null && _state == PlayerState.playing) return player.pause();
    if (player != null && _state == PlayerState.paused) return player.resume();

    setState(() => _loading = true);
    try {
      final file = await downloadAttachment(context, widget.attachment);
      final p = _player ??= AudioPlayer();
      if (_subscriptions.isEmpty) {
        _subscriptions.addAll([
          p.onPlayerStateChanged.listen((s) => mounted ? setState(() => _state = s) : null),
          p.onPositionChanged.listen((d) => mounted ? setState(() => _position = d) : null),
          p.onDurationChanged.listen((d) => mounted ? setState(() => _duration = d) : null),
          p.onPlayerComplete.listen((_) => mounted ? setState(() => _position = Duration.zero) : null),
        ]);
      }
      await p.play(DeviceFileSource(file.path));
    } on Object catch (e) {
      if (mounted) showMessage(context, e is ApiException ? errorMessage(e) : 'No se pudo reproducir la nota de voz.');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final playing = _state == PlayerState.playing;
    final total = _duration.inMilliseconds;
    return SizedBox(
      width: 240,
      child: Row(
        children: [
          IconButton(
            tooltip: playing ? 'Pausar' : 'Reproducir',
            onPressed: _loading ? null : _toggle,
            icon: _loading
                ? const SizedBox.square(dimension: 20, child: CircularProgressIndicator(strokeWidth: 2))
                : Icon(playing ? Icons.pause : Icons.play_arrow),
          ),
          Expanded(
            child: LinearProgressIndicator(
              value: total == 0 ? 0 : (_position.inMilliseconds / total).clamp(0, 1),
              borderRadius: BorderRadius.circular(2),
            ),
          ),
          const SizedBox(width: 8),
          Text(formatClockDuration(playing || _position > Duration.zero ? _position : _duration)),
        ],
      ),
    );
  }
}
