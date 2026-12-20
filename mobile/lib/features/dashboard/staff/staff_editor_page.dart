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

/// Edita a un empleado: su horario semanal (con turno partido), lo que sabe
/// hacer y sus bloqueos (fuera de servicio).
class StaffEditorPage extends StatefulWidget {
  const StaffEditorPage({super.key, required this.member});

  final StaffMember member;

  @override
  State<StaffEditorPage> createState() => _StaffEditorPageState();
}

class _StaffEditorPageState extends State<StaffEditorPage> {
  late final _eps = TextEditingController(text: widget.member.employee.eps);
  late final _pension = TextEditingController(text: widget.member.employee.pension);
  late final Map<Weekday, List<TimeRange>> _schedule = {
    for (final day in Weekday.values) day: [...widget.member.employee.rangesOf(day)],
  };
  late final Set<String> _services = {...widget.member.employee.skills.serviceIds};
  late final Set<String> _extras = {...widget.member.employee.skills.extraIds};
  late var _homeService = widget.member.employee.skills.homeService;
  late final Future<(List<Service>, List<Extra>)> _catalog = _loadCatalog();
  late Future<List<TimeOff>> _timeOffs = _loadTimeOffs();
  var _saving = false;
  String? _error;

  AgendaAdminApi get _api => AppDeps.of(context).agendaAdminApi;

  Future<(List<Service>, List<Extra>)> _loadCatalog() {
    final catalog = AppDeps.of(context).catalogAdminApi;
    return (catalog.services(), catalog.extras()).wait;
  }

  Future<List<TimeOff>> _loadTimeOffs() => AppDeps.of(context).agendaAdminApi.timeOffs(widget.member.id);

  @override
  void dispose() {
    _eps.dispose();
    _pension.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    final employee = EmployeeData(
      eps: _eps.text.trim(),
      pension: _pension.text.trim(),
      schedule: [
        for (final MapEntry(key: day, value: ranges) in _schedule.entries)
          if (ranges.isNotEmpty) DaySchedule(day: day, ranges: ranges),
      ],
      skills: Skills(serviceIds: _services.toList(), extraIds: _extras.toList(), homeService: _homeService),
    );
    try {
      await _api.updateStaff(widget.member.id, employee);
      if (!mounted) return;
      showMessage(context, 'Guardamos el horario y las habilidades de ${widget.member.name}.');
      Navigator.of(context).pop();
    } on ApiException catch (e) {
      setState(() {
        _saving = false;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : e.fields.values.toSet().join('\n');
      });
    } on Object catch (e) {
      setState(() {
        _saving = false;
        _error = errorMessage(e);
      });
    }
  }

  Future<void> _remove() async {
    if (!await confirm(
      context,
      title: 'Sacar del personal',
      message: '${widget.member.name} deja de recibir citas y pierde el rol de manicurista. Su cuenta sigue igual.',
      action: 'Sacar',
    )) {
      return;
    }
    try {
      await _api.removeStaff(widget.member.id);
      if (mounted) Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorMessage(e));
    }
  }

  /// Pide un turno con dos selectores de hora; `null` si se canceló.
  Future<TimeRange?> _pickRange([TimeRange? current]) async {
    TimeOfDay parse(String? text, int fallback) {
      final parts = text?.split(':');
      if (parts == null || parts.length != 2) return TimeOfDay(hour: fallback, minute: 0);
      return TimeOfDay(hour: int.parse(parts[0]), minute: int.parse(parts[1]));
    }

    String format(TimeOfDay t) => '${t.hour.toString().padLeft(2, '0')}:${t.minute.toString().padLeft(2, '0')}';

    final start = await showTimePicker(context: context, helpText: 'Empieza', initialTime: parse(current?.start, 9));
    if (start == null || !mounted) return null;
    final end = await showTimePicker(context: context, helpText: 'Termina', initialTime: parse(current?.end, 18));
    if (end == null) return null;
    return TimeRange(start: format(start), end: format(end));
  }

  Future<void> _editTimeOff([TimeOff? off]) async {
    final saved = await showDialog<List<AppointmentItem>>(
      context: context,
      builder: (_) => _TimeOffDialog(member: widget.member, timeOff: off),
    );
    if (saved == null || !mounted) return;
    setState(() {
      _timeOffs = _loadTimeOffs();
    });
    if (saved.isEmpty) return showMessage(context, 'Guardamos el bloqueo.');
    await showDialog<void>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Citas en conflicto'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: 8,
          children: [
            const Text('El bloqueo no las borra. Reasígnalas desde la Agenda:'),
            for (final item in saved)
              Text(
                '• ${formatLongDay(item.startsAt)} ${formatClock(item.startsAt)}: ${item.serviceName} de ${item.personName}',
              ),
          ],
        ),
        actions: [AppButton.text(label: 'Entendido', onPressed: () => Navigator.of(context).pop())],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final member = widget.member;

    return Scaffold(
      appBar: AppTopBar(
        title: member.name,
        actions: [
          IconButton(tooltip: 'Sacar del personal', icon: const Icon(Icons.person_remove_outlined), onPressed: _remove),
        ],
      ),
      bottomNavigationBar: SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 12),
          child: AppButton(label: 'Guardar', loading: _saving, onPressed: _save),
        ),
      ),
      body: PageBody(
        children: [
          Text('${member.email} · ${member.phone}', style: text.bodyMedium),
          if (_error case final error?) MessageBanner(error),
          Text('Horario semanal', style: text.titleLarge),
          for (final day in Weekday.values) _dayRow(day),
          Text('Qué hace', style: text.titleLarge),
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Hace servicios a domicilio'),
            value: _homeService,
            onChanged: (value) => setState(() => _homeService = value),
          ),
          FutureBuilder(
            future: _catalog,
            builder: (context, snapshot) {
              if (snapshot.hasError) return Text(errorMessage(snapshot.error!));
              final (services, extras) = snapshot.data ?? (null, null);
              if (services == null || extras == null) return const Center(child: CircularProgressIndicator());
              return Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 8,
                children: [
                  Text('Servicios', style: text.titleMedium),
                  _chips({for (final s in services) s.id: s.draft.name}, _services),
                  Text('Extras', style: text.titleMedium),
                  _chips({for (final e in extras) e.id: e.name}, _extras),
                ],
              );
            },
          ),
          Row(
            children: [
              Expanded(child: Text('Bloqueos', style: text.titleLarge)),
              AppButton.text(label: 'Bloquear', icon: Icons.block, onPressed: () => _editTimeOff()),
            ],
          ),
          FutureBuilder(
            future: _timeOffs,
            builder: (context, snapshot) => switch (snapshot) {
              AsyncSnapshot(hasError: true, :final error) => Text(errorMessage(error!)),
              AsyncSnapshot(data: []) => const Text('Sin bloqueos por delante.'),
              AsyncSnapshot(:final data?) => Column(
                children: [
                  for (final off in data)
                    ListTile(
                      contentPadding: EdgeInsets.zero,
                      leading: const Icon(Icons.event_busy_outlined),
                      title: Text(off.reason.isEmpty ? 'Fuera de servicio' : off.reason),
                      subtitle: Text(
                        '${formatLongDay(off.startsAt)} ${formatClock(off.startsAt)} → '
                        '${formatLongDay(off.endsAt)} ${formatClock(off.endsAt)}',
                      ),
                      onTap: () => _editTimeOff(off),
                      trailing: IconButton(
                        tooltip: 'Quitar bloqueo',
                        icon: const Icon(Icons.delete_outline),
                        onPressed: () async {
                          try {
                            await _api.deleteTimeOff(off.id);
                            setState(() {
                              _timeOffs = _loadTimeOffs();
                            });
                          } on Object catch (e) {
                            if (context.mounted) showMessage(context, errorMessage(e));
                          }
                        },
                      ),
                    ),
                ],
              ),
              _ => const Center(child: CircularProgressIndicator()),
            },
          ),
          Text('Datos laborales', style: text.titleLarge),
          AppTextField(label: 'EPS', controller: _eps, maxLength: 80),
          AppTextField(label: 'Fondo de pensiones', controller: _pension, maxLength: 80),
        ],
      ),
    );
  }

  Widget _dayRow(Weekday day) {
    final ranges = _schedule[day]!;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.center,
      children: [
        SizedBox(width: 96, child: Text(day.label)),
        Expanded(
          child: Wrap(
            spacing: 8,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (ranges.isEmpty) const Text('No trabaja'),
              for (final (i, range) in ranges.indexed)
                InputChip(
                  label: Text('${range.start}–${range.end}'),
                  onPressed: () async {
                    final edited = await _pickRange(range);
                    if (edited != null) setState(() => ranges[i] = edited);
                  },
                  onDeleted: () => setState(() => ranges.removeAt(i)),
                ),
              IconButton(
                tooltip: 'Agregar turno el ${day.label.toLowerCase()}',
                icon: const Icon(Icons.add),
                onPressed: () async {
                  final added = await _pickRange();
                  if (added != null) setState(() => ranges.add(added));
                },
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _chips(Map<String, String> options, Set<String> selected) => Wrap(
    spacing: 8,
    runSpacing: 8,
    children: [
      if (options.isEmpty) const Text('Todavía no hay en el catálogo.'),
      for (final MapEntry(key: id, value: name) in options.entries)
        FilterChip(
          label: Text(name),
          selected: selected.contains(id),
          onSelected: (on) => setState(() => on ? selected.add(id) : selected.remove(id)),
        ),
    ],
  );
}

/// Crea o edita un bloqueo. Cierra con las citas en conflicto (vacío si no
/// hay), o `null` si se canceló.
class _TimeOffDialog extends StatefulWidget {
  const _TimeOffDialog({required this.member, this.timeOff});

  final StaffMember member;
  final TimeOff? timeOff;

  @override
  State<_TimeOffDialog> createState() => _TimeOffDialogState();
}

class _TimeOffDialogState extends State<_TimeOffDialog> {
  late var _start = toLocal(widget.timeOff?.startsAt ?? DateTime.now())
      .copyWith(second: 0, millisecond: 0, microsecond: 0);
  late var _end = widget.timeOff == null ? _start.add(const Duration(hours: 1)) : toLocal(widget.timeOff!.endsAt);
  late final _reason = TextEditingController(text: widget.timeOff?.reason);
  var _saving = false;
  String? _error;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  /// Pide día y hora; [value] es hora de pared del local.
  Future<DateTime?> _pick(DateTime value) async {
    final day = await showDatePicker(
      context: context,
      initialDate: value,
      firstDate: value.subtract(const Duration(days: 365)),
      lastDate: value.add(const Duration(days: 365)),
    );
    if (day == null || !mounted) return null;
    final time = await showTimePicker(
      context: context,
      initialTime: TimeOfDay(hour: value.hour, minute: value.minute),
    );
    if (time == null) return null;
    return DateTime(day.year, day.month, day.day, time.hour, time.minute);
  }

  Future<void> _save() async {
    setState(() => _saving = true);
    try {
      final (_, conflicts) = await AppDeps.of(context).agendaAdminApi.saveTimeOff(
        widget.member.id,
        id: widget.timeOff?.id,
        startsAt: fromLocal(_start),
        endsAt: fromLocal(_end),
        reason: _reason.text,
      );
      if (mounted) Navigator.of(context).pop(conflicts);
    } on Object catch (e) {
      setState(() {
        _saving = false;
        _error = e is ApiException && e.fields.isNotEmpty ? e.fields.values.first : errorMessage(e);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    String label(DateTime wall) => '${formatLongDay(wall, utc: false)} ${formatClock(fromLocal(wall))}';
    return AlertDialog(
      title: Text(widget.timeOff == null ? 'Bloquear a ${widget.member.name}' : 'Editar bloqueo'),
      content: SizedBox(
        width: 400,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 12,
          children: [
            OutlinedButton.icon(
              icon: const Icon(Icons.play_arrow_outlined),
              label: Text('Desde: ${label(_start)}'),
              onPressed: () async {
                final picked = await _pick(_start);
                if (picked != null) setState(() => _start = picked);
              },
            ),
            OutlinedButton.icon(
              icon: const Icon(Icons.stop_outlined),
              label: Text('Hasta: ${label(_end)}'),
              onPressed: () async {
                final picked = await _pick(_end);
                if (picked != null) setState(() => _end = picked);
              },
            ),
            AppTextField(label: 'Motivo', hint: 'Opcional', controller: _reason, maxLength: 200),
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
}
