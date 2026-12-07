import 'dart:async';

import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/message_banner.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart';
import 'chat_widgets.dart';

/// Busca personas para escribirles o para un grupo. Sin buscar, muestra el
/// personal; al escribir, también clientes (si se pueden agregar).
/// Con [multiple] se eligen varias y se confirma; si no, la primera que se toca.
class ContactPickerPage extends StatefulWidget {
  const ContactPickerPage({super.key, required this.title, this.multiple = false, this.exclude = const {}});

  final String title;
  final bool multiple;

  /// IDs que no se ofrecen (ej. los que ya están en el grupo).
  final Set<String> exclude;

  static Future<List<Participant>?> open(
    BuildContext context, {
    required String title,
    bool multiple = false,
    Set<String> exclude = const {},
  }) => Navigator.of(context, rootNavigator: true).push(
    MaterialPageRoute(
      builder: (_) => ContactPickerPage(title: title, multiple: multiple, exclude: exclude),
    ),
  );

  @override
  State<ContactPickerPage> createState() => _ContactPickerPageState();
}

class _ContactPickerPageState extends State<ContactPickerPage> {
  final _query = TextEditingController();
  final _selected = <String, Participant>{};
  List<Participant>? _results;
  String? _error;
  Timer? _debounce;
  var _request = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _search());
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _query.dispose();
    super.dispose();
  }

  Future<void> _search() async {
    final request = ++_request;
    try {
      final results = await AppDeps.of(context).chatApi.contacts(_query.text);
      if (mounted && request == _request) {
        setState(() {
          _results = results;
          _error = null;
        });
      }
    } on ApiException catch (e) {
      if (mounted && request == _request) setState(() => _error = errorMessage(e));
    }
  }

  void _tap(Participant p) {
    if (!widget.multiple) {
      Navigator.of(context).pop([p]);
      return;
    }
    setState(() => _selected.containsKey(p.id) ? _selected.remove(p.id) : _selected[p.id] = p);
  }

  @override
  Widget build(BuildContext context) {
    final results = (_results ?? const <Participant>[]).where((p) => !widget.exclude.contains(p.id)).toList();
    return Scaffold(
      appBar: AppBar(title: Text(widget.title)),
      floatingActionButton: widget.multiple && _selected.isNotEmpty
          ? FloatingActionButton.extended(
              icon: const Icon(Icons.check),
              label: Text('Listo (${_selected.length})'),
              onPressed: () => Navigator.of(context).pop(_selected.values.toList()),
            )
          : null,
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.all(16),
            child: TextField(
              controller: _query,
              autofocus: true,
              decoration: const InputDecoration(
                prefixIcon: Icon(Icons.search),
                hintText: 'Nombre, correo o teléfono',
                border: OutlineInputBorder(),
              ),
              onChanged: (_) {
                _debounce?.cancel();
                _debounce = Timer(const Duration(milliseconds: 300), _search);
              },
            ),
          ),
          if (widget.multiple && _selected.isNotEmpty)
            SizedBox(
              height: 48,
              child: ListView(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.symmetric(horizontal: 16),
                children: [
                  for (final p in _selected.values)
                    Padding(
                      padding: const EdgeInsets.only(right: 8),
                      child: InputChip(label: Text(p.name), onDeleted: () => setState(() => _selected.remove(p.id))),
                    ),
                ],
              ),
            ),
          if (_error != null) Padding(padding: const EdgeInsets.all(16), child: MessageBanner(_error!)),
          Expanded(
            child: _results == null
                ? const Center(child: CircularProgressIndicator())
                : results.isEmpty
                ? const EmptyView(icon: Icons.person_search_outlined, message: 'No hay nadie con ese nombre.')
                : ListView.builder(
                    itemCount: results.length,
                    itemBuilder: (context, i) {
                      final p = results[i];
                      return ListTile(
                        leading: ParticipantAvatar(name: p.name, avatar: p.avatar),
                        title: Text(p.name),
                        subtitle: Text([p.role, if (p.phone.isNotEmpty) p.phone].join(' · ')),
                        trailing: widget.multiple
                            ? Checkbox(value: _selected.containsKey(p.id), onChanged: (_) => _tap(p))
                            : null,
                        onTap: () => _tap(p),
                      );
                    },
                  ),
          ),
        ],
      ),
    );
  }
}
