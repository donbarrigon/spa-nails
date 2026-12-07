import 'dart:async';

import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_top_bar.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart';
import 'chat_widgets.dart';
import 'contact_picker_page.dart';
import 'conversation_page.dart';

/// Los mensajes: la conversación con el spa, los grupos y, para el
/// personal, las de los clientes y los directos. Se actualiza en vivo.
class ConversationsPage extends StatefulWidget {
  const ConversationsPage({super.key});

  @override
  State<ConversationsPage> createState() => _ConversationsPageState();
}

class _ConversationsPageState extends State<ConversationsPage> {
  late final _deps = AppDeps.of(context);
  final _subscriptions = <StreamSubscription<Object?>>[];
  List<Conversation>? _conversations;
  String? _error;
  var _opening = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _subscriptions
        ..add(_deps.live.messages.listen((_) => _load()))
        ..add(_deps.live.conversationRead.listen((_) => _load()))
        ..add(_deps.live.resync.listen((_) => _load()));
      _load();
    });
  }

  @override
  void dispose() {
    for (final s in _subscriptions) {
      unawaited(s.cancel());
    }
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final conversations = await _deps.chatApi.conversations();
      if (mounted) {
        setState(() {
          _conversations = conversations;
          _error = null;
        });
      }
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = errorMessage(e));
    }
  }

  Future<void> _open(Future<Conversation> Function() get) async {
    if (_opening) return;
    setState(() => _opening = true);
    try {
      final conversation = await get();
      if (!mounted) return;
      await ConversationPage.open(context, conversation.id, conversation: conversation);
      unawaited(_load());
    } on ApiException catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _opening = false);
    }
  }

  Future<void> _newMessage() async {
    final canGroup = userCan(context, 'conversations.create');
    final choice = canGroup
        ? await showModalBottomSheet<String>(
            context: context,
            showDragHandle: true,
            builder: (context) => SafeArea(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  ListTile(
                    leading: const Icon(Icons.person_outline),
                    title: const Text('Mensaje a una persona'),
                    onTap: () => Navigator.pop(context, 'person'),
                  ),
                  ListTile(
                    leading: const Icon(Icons.group_add_outlined),
                    title: const Text('Nuevo grupo'),
                    subtitle: const Text('Interno o con clientes'),
                    onTap: () => Navigator.pop(context, 'group'),
                  ),
                ],
              ),
            ),
          )
        : 'person';
    if (!mounted || choice == null) return;
    if (choice == 'group') return _newGroup();

    final picked = await ContactPickerPage.open(context, title: 'Nuevo mensaje');
    final person = picked?.firstOrNull;
    if (person == null || !mounted) return;
    await _open(() => person.isStaff ? _deps.chatApi.direct(person.id) : _deps.chatApi.withCustomer(person.id));
  }

  Future<void> _newGroup() async {
    final members = await ContactPickerPage.open(context, title: 'Personas del grupo', multiple: true);
    if (members == null || members.isEmpty || !mounted) return;
    final controller = TextEditingController();
    final title = await showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Nombre del grupo'),
        content: TextField(
          controller: controller,
          autofocus: true,
          maxLength: 80,
          decoration: const InputDecoration(hintText: 'Ej. Turno de la tarde'),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancelar')),
          FilledButton(onPressed: () => Navigator.pop(context, controller.text.trim()), child: const Text('Crear')),
        ],
      ),
    );
    if (title == null || title.isEmpty) return;
    await _open(() => _deps.chatApi.createGroup(title, [for (final m in members) m.id]));
  }

  @override
  Widget build(BuildContext context) {
    final user = currentUser(context);
    final isStaff = user?.isEmployee == true || (user?.can('conversations.viewAny') ?? false);
    final conversations = _conversations;
    final hasSpa = conversations?.any((c) => c.isWithSpa) ?? true;

    return Scaffold(
      appBar: const AppTopBar(title: 'Mensajes', showMenu: true),
      floatingActionButton: isStaff
          ? FloatingActionButton.extended(
              icon: const Icon(Icons.edit_outlined),
              label: const Text('Nuevo'),
              onPressed: _newMessage,
            )
          : null,
      body: switch ((conversations, _error)) {
        (null, final String error) => FailureView(message: error, onRetry: _load),
        (null, _) => const Center(child: CircularProgressIndicator()),
        (final list?, _) => RefreshIndicator(
          onRefresh: _load,
          child: ListView(
            padding: const EdgeInsets.only(bottom: 96),
            children: [
              if (!isStaff && !hasSpa)
                ListTile(
                  leading: const ParticipantAvatar(name: '', spa: true),
                  title: const Text('Escríbele al spa'),
                  subtitle: const Text('Pregunta, cambia una cita o manda una foto de lo que quieres'),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: () => _open(_deps.chatApi.spa),
                ),
              if (list.isEmpty && isStaff)
                const Padding(
                  padding: EdgeInsets.all(32),
                  child: EmptyView(icon: Icons.forum_outlined, message: 'Todavía no hay mensajes.'),
                ),
              for (final c in list) _ConversationTile(c, onTap: () => _open(() async => c)),
            ],
          ),
        ),
      },
    );
  }
}

class _ConversationTile extends StatelessWidget {
  const _ConversationTile(this.conversation, {required this.onTap});

  final Conversation conversation;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = conversation;
    final text = Theme.of(context).textTheme;
    final unread = c.unread > 0;
    final last = c.lastMessage;
    final who = switch (last?.sender) {
      final s? when c.kind != ConversationKind.direct && s.id != currentUser(context)?.id => '${s.name}: ',
      final s? when s.id == currentUser(context)?.id => 'Tú: ',
      _ => '',
    };
    return ListTile(
      leading: c.kind == ConversationKind.group
          ? const CircleAvatar(radius: 20, child: Icon(Icons.groups_outlined))
          : ParticipantAvatar(name: c.title, avatar: c.avatar, spa: c.isWithSpa),
      title: Text(
        c.title,
        overflow: TextOverflow.ellipsis,
        style: unread ? text.titleMedium?.copyWith(fontWeight: FontWeight.w700) : text.titleMedium,
      ),
      subtitle: Text(
        last == null ? 'Sin mensajes' : '$who${last.preview}',
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: unread ? text.bodyMedium?.copyWith(fontWeight: FontWeight.w600) : null,
      ),
      trailing: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        crossAxisAlignment: CrossAxisAlignment.end,
        spacing: 4,
        children: [
          if (c.lastMessageAt case final at?) Text(messageTime(at), style: text.labelSmall),
          UnreadBadge(c.unread),
        ],
      ),
      onTap: onTap,
    );
  }
}
