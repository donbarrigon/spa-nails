import 'dart:async';

import 'package:client/client.dart';
import 'package:shared/shared.dart';
import 'package:web/web.dart' as web;

import '../components/app_button.dart';
import '../components/app_text_field.dart';
import '../components/message_banner.dart';
import '../core/page.dart';
import '../inbox/inbox.dart';

/// Cancelar o reprogramar desde el detalle de la cita
/// (`appointments/show.html`): dentro del plazo al momento, fuera como
/// solicitud con motivo.
void initAppointmentChange() {
  final root = query('#appointment-change');
  if (root == null) return;
  _AppointmentChange(root).start();
}

enum _Mode { cancel, reschedule }

final class _AppointmentChange {
  _AppointmentChange(this.root)
    : _form = query('#change-form', root)!,
      _error = MessageBanner.byId('change-error'),
      _submit = AppButton(query('#change-submit', root)!);

  final web.Element root;
  final web.Element _form;
  final MessageBanner _error;
  final AppButton _submit;
  final _api = BookingApi(browserApi);

  late final _id = root.getAttribute('data-appointment')!;
  late final _onTime = root.hasAttribute('data-in-window');
  late final _reason = AppTextField.of(_form, 'reason');
  late final _date = AppTextField.of(_form, 'change_date');
  late final _time = _onTime ? null : AppTextField.of(_form, 'change_time');
  late final _slots = query('#change-slots', _form);

  _Mode? _mode;
  DateTime? _slot;
  var _request = 0;

  void start() {
    query('#change-cancel', root)!.onClick.listen((_) => _open(_Mode.cancel));
    query('#change-reschedule', root)!.onClick.listen((_) => _open(_Mode.reschedule));
    query('#change-back', root)!.onClick.listen((_) => _close());
    _form.onSubmit.listen((e) {
      e.preventDefault();
      unawaited(_send());
    });
    final dateInput = query('input', _date.root)! as web.HTMLInputElement;
    final today = toLocal(DateTime.now());
    dateInput.min = formatIsoDate(DateTime(today.year, today.month, today.day));
    if (_onTime) dateInput.onChange.listen((_) => _loadSlots());
    query('select', root)?.onChange.listen((_) => _loadSlots());
  }

  List<String> get _itemIds {
    final scope = (query('select', root) as web.HTMLSelectElement?)?.value ?? '';
    return scope.isEmpty ? const [] : scope.split(',');
  }

  void _open(_Mode mode) {
    _mode = mode;
    _error.message = null;
    _reason.error = null;
    query('#change-title', _form)!.textContent = switch ((mode, _onTime)) {
      (_Mode.cancel, true) => 'Cancelar: se libera el horario al momento.',
      (_Mode.cancel, false) => 'Solicitar cancelación: el spa la revisa y puede cobrar un recargo.',
      (_Mode.reschedule, true) => 'Elige el nuevo horario. La manicurista lo confirma.',
      (_Mode.reschedule, false) => 'Solicitar otro horario: el spa confirma o te contacta.',
    };
    query('[data-reschedule]', _form)!.toggleAttribute('hidden', mode != _Mode.reschedule);
    query('[data-change-actions]', root)!.setAttribute('hidden', '');
    _form.removeAttribute('hidden');
    query('#change-submit span', _form)!.textContent = switch ((mode, _onTime)) {
      (_Mode.cancel, true) => 'Cancelar cita',
      (_Mode.reschedule, true) => 'Reprogramar',
      _ => 'Enviar solicitud',
    };
  }

  void _close() {
    _form.setAttribute('hidden', '');
    query('[data-change-actions]', root)!.removeAttribute('hidden');
  }

  Future<void> _loadSlots() async {
    final slots = _slots;
    if (!_onTime || slots == null || _mode != _Mode.reschedule || _date.value.isEmpty) return;
    _slot = null;
    final request = ++_request;
    slots.textContent = 'Buscando horarios…';
    try {
      final day = await _api.rescheduleSlots(_id, DateTime.parse(_date.value), itemIds: _itemIds);
      if (request != _request) return;
      slots.textContent = '';
      if (day.closed || day.slots.isEmpty) {
        slots.append(
          element(
            'p',
            className: 'booking-slots__empty text-body-small text-variant',
            text: day.closed ? 'Ese día estamos cerrados.' : 'No hay horarios ese día. Prueba otro.',
          ),
        );
        return;
      }
      for (final slot in day.slots) {
        final button = element('button', className: 'booking-slot', text: formatClock(slot.startsAt))
          ..setAttribute('type', 'button')
          ..setAttribute('aria-pressed', 'false');
        button.onClick.listen((_) {
          for (final other in queryAll('.booking-slot', slots)) {
            other.setAttribute('aria-pressed', 'false');
          }
          button.setAttribute('aria-pressed', 'true');
          _slot = slot.startsAt;
        });
        slots.append(button);
      }
    } on ApiException catch (e) {
      if (request == _request) slots.textContent = ApiErrors.of(e);
    }
  }

  Future<void> _send() async {
    _error.message = null;
    _reason.error = null;
    final reason = _reason.value.trim();
    if (!_onTime && reason.isEmpty) {
      _reason.error = 'Escribe el motivo.';
      return;
    }
    DateTime? startsAt;
    if (_mode == _Mode.reschedule) {
      if (_onTime) {
        startsAt = _slot;
        if (startsAt == null) {
          _error.message = 'Elige uno de los horarios disponibles.';
          return;
        }
      } else {
        final time = _time?.value ?? '';
        if (_date.value.isEmpty || time.isEmpty) {
          _error.message = 'Elige el día y la hora que prefieres.';
          return;
        }
        final day = DateTime.parse(_date.value);
        final parts = time.split(':');
        startsAt = fromLocal(DateTime(day.year, day.month, day.day, int.parse(parts[0]), int.parse(parts[1])));
      }
    }

    _submit.loading = true;
    try {
      if (_mode == _Mode.cancel) {
        await _api.cancel(_id, itemIds: _itemIds, reason: reason);
      } else {
        await _api.reschedule(_id, itemIds: _itemIds, startsAt: startsAt, reason: reason);
      }
      go(web.window.location.pathname);
    } on ApiException catch (e) {
      _submit.loading = false;
      if (e.fields['reason'] case final message?) _reason.error = message;
      _error.message = e.fields.isEmpty ? ApiErrors.of(e) : e.fields.values.first;
    }
  }
}
