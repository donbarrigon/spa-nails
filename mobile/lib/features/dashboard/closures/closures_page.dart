import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';

/// Los días que el local cierra (festivos, vacaciones). Ese día el cliente
/// no ve horarios; el personal sí puede agendar.
class ClosuresPage extends StatefulWidget {
  const ClosuresPage({super.key});

  @override
  State<ClosuresPage> createState() => _ClosuresPageState();
}

class _ClosuresPageState extends State<ClosuresPage> {
  late Future<List<Closure>> _closures = _load();

  Future<List<Closure>> _load() => AppDeps.of(context).agendaAdminApi.closures();

  void _reload() => setState(() {
    _closures = _load();
  });

  Future<void> _edit([Closure? closure]) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _ClosureDialog(closure: closure),
    );
    if (saved ?? false) _reload();
  }

  Future<void> _delete(Closure closure) async {
    try {
      await AppDeps.of(context).agendaAdminApi.deleteClosure(closure.id);
      if (mounted) showMessage(context, '"${closure.name}" quedó en la papelera.');
      _reload();
    } on Object catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final canCreate = userCan(context, 'closures.create');
    final canUpdate = userCan(context, 'closures.update');
    final canDelete = userCan(context, 'closures.delete');
    return Scaffold(
      appBar: const AppTopBar(title: 'Cierres', showMenu: true),
      floatingActionButton: canCreate
          ? FloatingActionButton.extended(
              icon: const Icon(Icons.add),
              label: const Text('Cerrar un día'),
              onPressed: _edit,
            )
          : null,
      body: FutureBuilder(
        future: _closures,
        builder: (context, snapshot) => switch (snapshot) {
          AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
          AsyncSnapshot(data: []) => const EmptyView(
            icon: Icons.event_busy_outlined,
            message: 'No hay cierres por delante.',
          ),
          AsyncSnapshot(:final data?) => PageBody(
            spacing: 8,
            children: [
              for (final closure in data)
                Card(
                  margin: EdgeInsets.zero,
                  child: ListTile(
                    leading: const Icon(Icons.event_busy_outlined),
                    title: Text(closure.name),
                    subtitle: Text(formatLongDay(DateTime.parse(closure.date), utc: false)),
                    onTap: canUpdate ? () => _edit(closure) : null,
                    trailing: canDelete
                        ? IconButton(
                            tooltip: 'Quitar cierre',
                            icon: const Icon(Icons.delete_outline),
                            onPressed: () => _delete(closure),
                          )
                        : null,
                  ),
                ),
              const SizedBox(height: 64),
            ],
          ),
          _ => const Center(child: CircularProgressIndicator()),
        },
      ),
    );
  }
}

class _ClosureDialog extends StatefulWidget {
  const _ClosureDialog({this.closure});

  final Closure? closure;

  @override
  State<_ClosureDialog> createState() => _ClosureDialogState();
}

class _ClosureDialogState extends State<_ClosureDialog> {
  late final _name = TextEditingController(text: widget.closure?.name);
  late DateTime? _date = widget.closure == null ? null : DateTime.parse(widget.closure!.date);
  var _saving = false;
  Map<String, String> _fields = const {};
  String? _error;

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _pick() async {
    final now = toLocal(DateTime.now());
    final today = DateTime(now.year, now.month, now.day);
    final picked = await showDatePicker(
      context: context,
      initialDate: _date ?? today,
      firstDate: today,
      lastDate: today.add(const Duration(days: 730)),
    );
    if (picked != null) setState(() => _date = picked);
  }

  Future<void> _save() async {
    final date = _date;
    if (date == null) return setState(() => _fields = const {'date': 'Elige el día.'});
    setState(() => _saving = true);
    try {
      await AppDeps.of(context).agendaAdminApi.saveClosure(id: widget.closure?.id, date: date, name: _name.text);
      if (mounted) Navigator.of(context).pop(true);
    } on ApiException catch (e) {
      setState(() {
        _saving = false;
        _fields = e.fields;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : null;
      });
    } on Object catch (e) {
      setState(() {
        _saving = false;
        _error = errorMessage(e);
      });
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.closure == null ? 'Cerrar un día' : 'Editar cierre'),
    content: SizedBox(
      width: 400,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 12,
        children: [
          AppTextField(
            key: ValueKey(_date),
            label: 'Día',
            readOnly: true,
            controller: TextEditingController(text: _date == null ? '' : formatLongDay(_date!, utc: false)),
            suffix: const Icon(Icons.calendar_today_outlined),
            error: _fields['date'],
            onTap: _pick,
          ),
          AppTextField(
            label: 'Motivo',
            hint: 'Ej. Navidad',
            controller: _name,
            maxLength: 80,
            textCapitalization: TextCapitalization.sentences,
            error: _fields['name'],
          ),
          if (_error case final error?) MessageBanner(error),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: _saving ? null : () => Navigator.of(context).pop()),
      AppButton(label: 'Guardar', expand: false, loading: _saving, onPressed: _save),
    ],
  );
}
