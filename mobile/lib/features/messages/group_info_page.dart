import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/page_body.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart';
import 'chat_widgets.dart';
import 'contact_picker_page.dart';

/// Un grupo: su nombre y sus miembros. Quien lo administra cambia el nombre,
/// agrega y saca; cualquiera puede salirse. Responde el grupo actualizado, o
/// `null` si el usuario se salió.
class GroupInfoPage extends StatefulWidget {
  const GroupInfoPage({super.key, required this.conversation});

  final Conversation conversation;

  static Future<Conversation?> open(BuildContext context, Conversation conversation) async {
    final result = await Navigator.of(
      context,
      rootNavigator: true,
    ).push<_Result>(MaterialPageRoute(builder: (_) => GroupInfoPage(conversation: conversation)));
    return switch (result) {
      _Left() => null,
      _Updated(:final conversation) => conversation,
      null => conversation,
    };
  }

  @override
  State<GroupInfoPage> createState() => _GroupInfoPageState();
}

sealed class _Result {}

final class _Left extends _Result {}

final class _Updated extends _Result {
  _Updated(this.conversation);
  final Conversation conversation;
}

class _GroupInfoPageState extends State<GroupInfoPage> {
  late var _group = widget.conversation;
  var _busy = false;

  ChatApi get _api => AppDeps.of(context).chatApi;

  Future<void> _run(Future<void> Function() action) async {
    setState(() => _busy = true);
    try {
      await action();
    } on ApiException catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _rename() async {
    final controller = TextEditingController(text: _group.title);
    final title = await showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Nombre del grupo'),
        content: TextField(controller: controller, autofocus: true, maxLength: 80),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancelar')),
          FilledButton(onPressed: () => Navigator.pop(context, controller.text.trim()), child: const Text('Guardar')),
        ],
      ),
    );
    if (title == null || title.isEmpty || title == _group.title) return;
    await _run(() async => _group = await _api.rename(_group.id, title));
  }

  Future<void> _add() async {
    final picked = await ContactPickerPage.open(
      context,
      title: 'Agregar al grupo',
      multiple: true,
      exclude: {for (final m in _group.members) m.id},
    );
    if (picked == null || picked.isEmpty) return;
    await _run(() async => _group = await _api.addMembers(_group.id, [for (final p in picked) p.id]));
  }

  Future<void> _remove(Participant member) async {
    final ok = await confirm(
      context,
      title: 'Sacar a ${member.name}',
      message: 'Ya no verá los mensajes del grupo.',
      action: 'Sacar',
    );
    if (!ok) return;
    await _run(() async {
      await _api.removeMember(_group.id, member.id);
      _group = await _api.conversation(_group.id);
    });
  }

  Future<void> _leave() async {
    final me = currentUser(context)?.id;
    if (me == null) return;
    if (!await confirm(context, title: 'Salir del grupo', message: 'Ya no verás sus mensajes.', action: 'Salir')) {
      return;
    }
    await _run(() async {
      await _api.removeMember(_group.id, me);
      if (mounted) Navigator.of(context).pop(_Left());
    });
  }

  @override
  Widget build(BuildContext context) {
    final me = currentUser(context)?.id;
    final text = Theme.of(context).textTheme;
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) Navigator.of(context).pop(_Updated(_group));
      },
      child: Scaffold(
        appBar: AppBar(
          title: const Text('Grupo'),
          actions: [
            if (_group.canManage)
              IconButton(
                tooltip: 'Cambiar nombre',
                icon: const Icon(Icons.edit_outlined),
                onPressed: _busy ? null : _rename,
              ),
          ],
        ),
        body: PageBody(
          spacing: 8,
          children: [
            Text(_group.title, style: text.headlineSmall),
            Text('${_group.members.length} miembros', style: text.bodyMedium),
            if (_busy) const LinearProgressIndicator(),
            if (_group.canManage)
              ListTile(
                contentPadding: EdgeInsets.zero,
                leading: const CircleAvatar(child: Icon(Icons.person_add_alt)),
                title: const Text('Agregar personas'),
                onTap: _busy ? null : _add,
              ),
            for (final m in _group.members)
              ListTile(
                contentPadding: EdgeInsets.zero,
                leading: ParticipantAvatar(name: m.name, avatar: m.avatar),
                title: Text(m.id == me ? '${m.name} (tú)' : m.name),
                subtitle: Text(m.role),
                trailing: _group.canManage && m.id != me
                    ? IconButton(
                        tooltip: 'Sacar del grupo',
                        icon: const Icon(Icons.person_remove_outlined),
                        onPressed: _busy ? null : () => _remove(m),
                      )
                    : null,
              ),
            const SizedBox(height: 16),
            OutlinedButton.icon(
              icon: const Icon(Icons.logout),
              label: const Text('Salir del grupo'),
              onPressed: _busy ? null : _leave,
            ),
          ],
        ),
      ),
    );
  }
}
