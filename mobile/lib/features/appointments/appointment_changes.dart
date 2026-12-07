import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_button.dart';
import '../../components/app_text_field.dart';

/// Pregunta a qué aplica un cambio: toda la cita, lo de una persona o un
/// servicio. Responde los ids (vacío = toda la cita), o `null` si se cerró.
/// Con un solo servicio no pregunta.
Future<List<String>?> pickScope(BuildContext context, Appointment appointment, {required String title}) async {
  final items = appointment.changeableItems;
  if (items.length <= 1) return const [];
  final people = <String, List<AppointmentItem>>{};
  for (final item in items) {
    (people[item.personName] ??= []).add(item);
  }

  return showModalBottomSheet<List<String>>(
    context: context,
    showDragHandle: true,
    isScrollControlled: true,
    builder: (context) => SafeArea(
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(24, 0, 24, 8),
              child: Text(title, style: Theme.of(context).textTheme.titleLarge),
            ),
            ListTile(
              leading: const Icon(Icons.event_outlined),
              title: const Text('Toda la cita'),
              subtitle: Text('${items.length} servicios'),
              onTap: () => Navigator.pop(context, const <String>[]),
            ),
            if (people.length > 1)
              for (final MapEntry(key: person, value: theirs) in people.entries)
                if (theirs.length > 1)
                  ListTile(
                    leading: const Icon(Icons.person_outline),
                    title: Text('Todo lo de $person'),
                    subtitle: Text(theirs.map((i) => i.serviceName).join(', ')),
                    onTap: () => Navigator.pop(context, [for (final i in theirs) i.id]),
                  ),
            for (final item in items)
              ListTile(
                leading: const Icon(Icons.spa_outlined),
                title: Text('${item.serviceName} de ${item.personName}'),
                subtitle: Text('${formatClock(item.startsAt)} con ${item.employeeName}'),
                onTap: () => Navigator.pop(context, [item.id]),
              ),
          ],
        ),
      ),
    ),
  );
}

/// Pide un texto (el motivo); `null` si se cerró. Con [required] no deja
/// seguir vacío.
Future<String?> askText(
  BuildContext context, {
  required String title,
  required String label,
  required String action,
  String message = '',
  String hint = '',
  bool required = false,
}) => showDialog<String>(
  context: context,
  builder: (_) =>
      _TextDialog(title: title, label: label, action: action, message: message, hint: hint, required: required),
);

class _TextDialog extends StatefulWidget {
  const _TextDialog({
    required this.title,
    required this.label,
    required this.action,
    required this.message,
    required this.hint,
    required this.required,
  });

  final String title;
  final String label;
  final String action;
  final String message;
  final String hint;
  final bool required;

  @override
  State<_TextDialog> createState() => _TextDialogState();
}

class _TextDialogState extends State<_TextDialog> {
  final _text = TextEditingController();
  String? _error;

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  void _submit() {
    if (widget.required && _text.text.trim().isEmpty) {
      setState(() => _error = 'Escribe el motivo.');
      return;
    }
    Navigator.of(context).pop(_text.text.trim());
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.title),
    content: SizedBox(
      width: 420,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 12,
        children: [
          if (widget.message.isNotEmpty) Text(widget.message),
          AppTextField(label: widget.label, hint: widget.hint, controller: _text, maxLength: 500, error: _error),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: widget.action, expand: false, onPressed: _submit),
    ],
  );
}

/// Elige día y hora (fecha de pared del local); `null` si se cerró.
Future<DateTime?> pickDateTime(BuildContext context, {required DateTime initial}) async {
  final local = toLocal(initial);
  final now = toLocal(DateTime.now());
  final day = await showDatePicker(
    context: context,
    initialDate: local.isBefore(now) ? now : local,
    firstDate: DateTime(now.year, now.month, now.day),
    lastDate: now.add(const Duration(days: 365)),
  );
  if (day == null || !context.mounted) return null;
  final time = await showTimePicker(
    context: context,
    initialTime: TimeOfDay(hour: local.hour, minute: local.minute),
  );
  if (time == null) return null;

  return fromLocal(DateTime(day.year, day.month, day.day, time.hour, time.minute));
}

/// Una solicitud como la lee el cliente o el personal.
class RequestTile extends StatelessWidget {
  const RequestTile(this.request, {super.key, required this.appointment, this.trailing});

  final AppointmentRequest request;
  final Appointment appointment;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final items = [
      for (final item in appointment.items)
        if (request.itemIds.contains(item.id)) '${item.serviceName} de ${item.personName}',
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      spacing: 4,
      children: [
        Text('Solicitud: ${request.kind.label.toLowerCase()} · ${request.status.label}', style: text.titleSmall),
        Text(items.length == appointment.items.length ? 'Toda la cita' : items.join(', '), style: text.bodySmall),
        if (request.preferredStartsAt case final at?) Text('Prefiere: ${formatLongDay(at)}, ${formatClock(at)}'),
        if (request.reason.isNotEmpty) Text('Motivo: ${request.reason}'),
        if (request.surcharge > 0) Text('Recargo: ${formatMoney(request.surcharge)}'),
        if (request.decisionNote.isNotEmpty) Text('Respuesta: ${request.decisionNote}'),
        ?trailing,
      ],
    );
  }
}
