import 'dart:async';
import 'dart:js_interop';

import 'package:client/client.dart';
import 'package:shared/shared.dart';
import 'package:web/web.dart' as web;

import '../components/app_button.dart';
import '../components/app_text_field.dart';
import '../components/message_banner.dart';
import '../core/page.dart';

/// Reservar (`appointments/create.html`): una tarjeta por persona con su
/// servicio, extras y manicurista; el día; los horarios que encajan y el
/// botón de reservar. Cada cambio vuelve a pedir los horarios.
void initBookingPage() {
  final root = query('#booking');
  if (root == null) return;
  _BookingPage(root).start();
}

final class _BookingPage {
  _BookingPage(this.root)
    : _items = query('#booking-items', root)!,
      _slots = query('#booking-slots', root)!,
      _date = AppTextField.of(root, 'date'),
      _notes = AppTextField.of(root, 'notes'),
      _error = MessageBanner.byId('booking-error'),
      _submit = AppButton(query('#booking-submit', root)!);

  final web.Element root;
  final web.Element _items;
  final web.Element _slots;
  final AppTextField _date;
  final AppTextField _notes;
  final MessageBanner _error;
  final AppButton _submit;

  final _cards = <_ItemCard>[];
  final _details = <String, ServiceDetail>{};
  var _manicurists = const <Manicurist>[];
  List<Slot> _available = const [];
  Slot? _selected;
  var _next = 0;
  var _request = 0;

  Future<void> start() async {
    final input = query('input', _date.root)! as web.HTMLInputElement
      ..min = root.getAttribute('data-min-date') ?? ''
      ..max = root.getAttribute('data-max-date') ?? '';
    input.onChange.listen((_) => _refresh());
    query('#booking-add', root)!.onClick.listen((_) => _add());
    query('#booking-submit', root)!.onClick.listen((_) => _book());

    try {
      _manicurists = [
        for (final json in (await api('/api/booking/manicurists', method: 'GET')).body! as List<Object?>)
          Manicurist.fromJson(json! as Map<String, Object?>),
      ];
    } on ApiException catch (e) {
      _error.message = ApiErrors.of(e);
    }
    final card = _add(person: root.getAttribute('data-person') ?? '');
    final service = root.getAttribute('data-service') ?? '';
    if (service.isNotEmpty) {
      card.service.value = service;
      await _serviceChanged(card);
    }
  }

  _ItemCard _add({String person = ''}) {
    final template = query('#booking-item')! as web.HTMLTemplateElement;
    final fragment = template.content.cloneNode(true) as web.DocumentFragment;
    final element = fragment.querySelector('.booking-item')!;
    final n = _next++;
    for (final control in queryAll('[id^="field-"]', element)) {
      control.id = '${control.id}-$n';
    }
    for (final label in queryAll('label[for^="field-"]', element)) {
      label.setAttribute('for', '${label.getAttribute('for')}-$n');
    }
    _items.append(element);

    final card = _ItemCard(element);
    card.person.value = person;
    _cards.add(card);
    query('[data-item-remove]', element)!.onClick.listen((_) {
      if (_cards.length == 1) return;
      _cards.remove(card);
      element.remove();
      _changed();
    });
    query('select[name="service_id"]', element)!.onChange.listen((_) => _serviceChanged(card));
    query('select[name="employee_id"]', element)!.onChange.listen((_) => _refresh());
    query('input[name="person_name"]', element)!.onChange.listen((_) => _refresh());
    element.onChange.listen((e) {
      if ((e.target as web.Element?)?.getAttribute('name') == 'extra') _changed();
    });
    _syncRemoveButtons();
    return card;
  }

  Future<void> _serviceChanged(_ItemCard card) async {
    final id = card.service.value;
    card.detail = null;
    if (id.isNotEmpty) {
      try {
        card.detail = _details[id] ??= ServiceDetail.fromJson(
          (await api('/api/catalog/services/$id', method: 'GET')).json,
        );
      } on ApiException catch (e) {
        _error.message = ApiErrors.of(e);
      }
    }
    card.renderExtras();
    _changed();
  }

  /// Cambió algo que mueve el precio o quién puede hacerlo.
  void _changed() {
    for (final card in _cards) {
      card.renderManicurists(_manicurists);
    }
    _syncRemoveButtons();
    query('#booking-total', root)!.textContent = formatMoney(_cards.fold(0, (sum, c) => sum + c.price));
    _refresh();
  }

  void _syncRemoveButtons() {
    for (final card in _cards) {
      query('[data-item-remove]', card.element)!.toggleAttribute('hidden', _cards.length == 1);
    }
  }

  /// Pide los horarios del día elegido; el último pedido gana.
  Future<void> _refresh() async {
    _selected = null;
    _available = const [];
    final day = DateTime.tryParse(_date.value);
    if (day == null || _cards.any((c) => c.detail == null)) {
      _renderSlots(message: day == null ? 'Elige un día para ver los horarios.' : 'Elige el servicio de cada persona.');
      return;
    }

    final request = ++_request;
    _renderSlots(message: 'Buscando horarios…');
    try {
      final res = await api(
        '/api/booking/availability',
        body: {
          'date': formatIsoDate(day),
          'items': [for (final c in _cards) c.item.toJson()],
        },
      );
      if (request != _request) return;
      final found = AvailabilityDay.fromJson(res.json);
      _available = found.slots;
      _showItemErrors(const {});
      _renderSlots(
        message: switch (found) {
          AvailabilityDay(closed: true, :final closure) =>
            'Ese día estamos cerrados${closure == null ? '' : ' ($closure)'}. Si lo necesitas, escríbenos por WhatsApp.',
          AvailabilityDay(slots: []) =>
            'No hay horarios ese día para lo que elegiste. Prueba otro día u otra manicurista.',
          _ => null,
        },
      );
    } on ApiException catch (e) {
      if (request != _request) return;
      _showItemErrors(e.fields);
      _renderSlots(message: ApiErrors.of(e));
    }
  }

  void _renderSlots({String? message}) {
    _slots.innerHTML = ''.toJS;
    if (message != null) {
      _slots.append(
        web.document.createElement('p')
          ..className = 'booking-slots__empty text-body-small text-variant'
          ..textContent = message,
      );
      return;
    }
    for (final slot in _available) {
      final button = web.document.createElement('button')
        ..className = 'booking-slot'
        ..setAttribute('type', 'button')
        ..setAttribute('aria-pressed', 'false')
        ..setAttribute(
          'title',
          [for (final p in slot.items) '${formatClock(p.startsAt)} con ${p.employeeName}'].join('\n'),
        )
        ..textContent = formatClock(slot.startsAt);
      button.onClick.listen((_) {
        _selected = slot;
        for (final other in queryAll('.booking-slot', _slots)) {
          other.setAttribute('aria-pressed', '${other == button}');
        }
      });
      _slots.append(button);
    }
  }

  Future<void> _book() async {
    _error.message = null;
    final slot = _selected;
    if (slot == null) {
      _error.message = 'Elige uno de los horarios disponibles.';
      return;
    }

    _submit.loading = true;
    try {
      await api(
        '/api/appointments',
        body: {
          'starts_at': slot.startsAt.toUtc().toIso8601String(),
          'notes': _notes.value.trim(),
          'items': [for (final c in _cards) c.item.toJson()],
          'payment_method': (query('select[name="payment_method"]', root) as web.HTMLSelectElement?)?.value ?? '',
        },
      );
      showState(root, 'done');
      web.window.scrollTo(0.toJS, 0);
    } on ApiException catch (e) {
      _submit.loading = false;
      _showItemErrors(e.fields);
      _error.message = ApiErrors.of(e);
      if (e.status == 409) unawaited(_refresh());
    }
  }

  /// Los errores `items.N.campo` van al campo de esa tarjeta.
  void _showItemErrors(Map<String, String> fields) {
    for (final (i, card) in _cards.indexed) {
      card.person.error = fields['items.$i.person_name'];
      card.service.error = fields['items.$i.service_id'] ?? fields['items.$i.extra_ids'];
      card.employee.error = fields['items.$i.employee_id'];
    }
    _date.error = fields['date'];
  }
}

/// Una persona de la reserva.
final class _ItemCard {
  _ItemCard(this.element)
    : person = AppTextField.of(element, 'person_name'),
      service = AppTextField.of(element, 'service_id'),
      employee = AppTextField.of(element, 'employee_id');

  final web.Element element;
  final AppTextField person;
  final AppTextField service;
  final AppTextField employee;
  ServiceDetail? detail;

  List<String> get extraIds => [
    for (final box in queryAll('input[name="extra"]', element))
      if ((box as web.HTMLInputElement).checked) box.value,
  ];

  int get price {
    final detail = this.detail;
    if (detail == null) return 0;
    final extras = extraIds;
    return detail.card.finalPrice + detail.extras.where((e) => extras.contains(e.extraId)).fold(0, (s, e) => s + e.price);
  }

  BookingItem get item => BookingItem(
    personName: person.value,
    serviceId: service.value,
    extraIds: extraIds,
    employeeId: employee.value.isEmpty ? null : employee.value,
  );

  void renderExtras() {
    final box = query('[data-item-extras]', element)!;
    for (final old in queryAll('.booking-extra', box)) {
      old.remove();
    }
    final extras = detail?.extras ?? const <ExtraOption>[];
    box.toggleAttribute('hidden', extras.isEmpty);
    for (final extra in extras) {
      final label = web.document.createElement('label')..className = 'booking-extra';
      label
        ..append(
          web.document.createElement('input')
            ..setAttribute('type', 'checkbox')
            ..setAttribute('name', 'extra')
            ..setAttribute('value', extra.extraId),
        )
        ..append(web.document.createElement('span')..textContent = extra.name)
        ..append(
          web.document.createElement('span')
            ..textContent = '+${formatMoney(extra.price)} · ${formatDuration(extra.durationMin)}',
        );
      box.append(label);
    }
    query('[data-item-title]', element)!.textContent = detail?.card.name ?? 'Servicio';
  }

  /// Solo las manicuristas que hacen el servicio con esos extras.
  void renderManicurists(List<Manicurist> all) {
    final select = query('select', employee.root)! as web.HTMLSelectElement;
    final current = select.value;
    final able = [
      for (final m in all)
        if (detail != null && m.canDo(detail!.card.id, extraIds)) m,
    ];
    select.innerHTML = ''.toJS;
    select.append(web.document.createElement('option')..textContent = 'Cualquiera disponible');
    (select.firstElementChild! as web.HTMLOptionElement).value = '';
    for (final m in able) {
      select.append(
        (web.document.createElement('option') as web.HTMLOptionElement)
          ..value = m.id
          ..textContent = m.name,
      );
    }
    select.value = able.any((m) => m.id == current) ? current : '';
  }
}
