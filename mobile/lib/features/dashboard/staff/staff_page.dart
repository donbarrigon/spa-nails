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
import 'staff_editor_page.dart';

/// El personal: quién atiende, con un resumen de sus días de trabajo.
class StaffPage extends StatefulWidget {
  const StaffPage({super.key});

  @override
  State<StaffPage> createState() => _StaffPageState();
}

class _StaffPageState extends State<StaffPage> {
  late Future<List<StaffMember>> _staff = _load();

  Future<List<StaffMember>> _load() => AppDeps.of(context).agendaAdminApi.staff();

  void _reload() => setState(() {
    _staff = _load();
  });

  Future<void> _open(StaffMember member) async {
    await Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => StaffEditorPage(member: member)));
    _reload();
  }

  Future<void> _add() async {
    final added = await showDialog<StaffMember>(context: context, builder: (_) => const _AddStaffDialog());
    if (added == null || !mounted) return;
    showMessage(context, '${added.name} ahora es del personal. Ponle su horario y lo que hace.');
    await _open(added);
  }

  @override
  Widget build(BuildContext context) {
    final canUpdate = userCan(context, 'users.update');
    return Scaffold(
      appBar: const AppTopBar(title: 'Personal', showMenu: true),
      floatingActionButton: canUpdate
          ? FloatingActionButton.extended(
              icon: const Icon(Icons.person_add_alt),
              label: const Text('Agregar'),
              onPressed: _add,
            )
          : null,
      body: FutureBuilder(
        future: _staff,
        builder: (context, snapshot) => switch (snapshot) {
          AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
          AsyncSnapshot(data: []) => const EmptyView(
            icon: Icons.badge_outlined,
            message: 'Todavía no hay personal. Agrega una cuenta por su correo o teléfono.',
          ),
          AsyncSnapshot(:final data?) => PageBody(
            spacing: 8,
            children: [
              for (final member in data)
                Card(
                  margin: EdgeInsets.zero,
                  child: ListTile(
                    leading: const Icon(Icons.badge_outlined),
                    title: Text(member.name),
                    subtitle: Text(_workDays(member.employee)),
                    trailing: const Icon(Icons.chevron_right),
                    onTap: canUpdate ? () => _open(member) : null,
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

String _workDays(EmployeeData employee) {
  if (employee.schedule.isEmpty) return 'Sin horario';
  return [
    for (final day in employee.schedule)
      '${day.day.label.substring(0, 3)} ${day.ranges.map((r) => '${r.start}–${r.end}').join(', ')}',
  ].join(' · ');
}

class _AddStaffDialog extends StatefulWidget {
  const _AddStaffDialog();

  @override
  State<_AddStaffDialog> createState() => _AddStaffDialogState();
}

class _AddStaffDialogState extends State<_AddStaffDialog> {
  final _user = TextEditingController();
  var _saving = false;
  String? _error;
  String? _field;

  @override
  void dispose() {
    _user.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => _saving = true);
    try {
      final member = await AppDeps.of(context).agendaAdminApi.addStaff(_user.text);
      if (mounted) Navigator.of(context).pop(member);
    } on ApiException catch (e) {
      setState(() {
        _saving = false;
        _field = e.fields['user'];
        _error = _field == null ? ApiErrors.of(e) : null;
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
    title: const Text('Agregar al personal'),
    content: SizedBox(
      width: 400,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 12,
        children: [
          const Text('La persona debe tener cuenta. Recibe el rol de manicurista.'),
          AppTextField(
            label: 'Correo o teléfono',
            controller: _user,
            keyboardType: TextInputType.emailAddress,
            error: _field,
            autofocus: true,
            onSubmitted: (_) => _save(),
          ),
          if (_error case final error?) MessageBanner(error),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: _saving ? null : () => Navigator.of(context).pop()),
      AppButton(label: 'Agregar', expand: false, loading: _saving, onPressed: _save),
    ],
  );
}
