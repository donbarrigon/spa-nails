import 'dart:async';

import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_button.dart';
import '../../components/app_text_field.dart';
import '../../components/app_top_bar.dart';
import '../../components/message_banner.dart';
import '../../components/page_body.dart';
import '../../core/bloc/bloc_provider.dart';
import '../../core/bloc/bloc_widgets.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart';
import 'booking_bloc.dart';

/// Reservar una cita: una tarjeta por persona (servicio, extras y
/// manicurista), el día y los horarios que encajan. Con [staff] la agenda el
/// personal para un cliente, sin mirar horario ni cierres. Cierra con la
/// cita reservada.
class BookingPage extends StatelessWidget {
  const BookingPage({super.key, this.serviceId, this.person = '', this.staff = false});

  /// El servicio de la primera persona, si se llega desde su detalle.
  final String? serviceId;

  /// El nombre de la primera persona.
  final String person;
  final bool staff;

  /// Abre la reserva; responde la cita, o `null` si se salió.
  static Future<Appointment?> open(BuildContext context, {String? serviceId, String person = '', bool staff = false}) =>
      Navigator.of(context).push<Appointment>(
        MaterialPageRoute(
          fullscreenDialog: true,
          builder: (_) => BookingPage(serviceId: serviceId, person: person, staff: staff),
        ),
      );

  @override
  Widget build(BuildContext context) {
    final deps = AppDeps.of(context);
    return BlocProvider(
      create: () => BookingBloc(
        deps.catalogApi,
        deps.bookingApi,
        staff: staff ? deps.agendaAdminApi : null,
        serviceId: serviceId,
        person: person,
      ),
      child: _BookingView(staff: staff),
    );
  }
}

class _BookingView extends StatefulWidget {
  const _BookingView({required this.staff});

  final bool staff;

  @override
  State<_BookingView> createState() => _BookingViewState();
}

class _BookingViewState extends State<_BookingView> {
  final _notes = TextEditingController();
  PaymentMethod? _payment;
  final _guestName = TextEditingController();
  final _guestPhone = TextEditingController(text: '+57 ');

  @override
  void dispose() {
    for (final c in [_notes, _guestName, _guestPhone]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _pickDay(BookingBloc bloc) async {
    final today = toLocal(DateTime.now());
    final first = DateTime(today.year, today.month, today.day);
    final day = await showDatePicker(
      context: context,
      initialDate: bloc.state.day ?? first,
      firstDate: widget.staff ? first.subtract(const Duration(days: 30)) : first,
      lastDate: first.add(Duration(days: widget.staff ? 365 : 90)),
    );
    if (day != null) bloc.add(BookingDayChosen(day));
  }

  @override
  Widget build(BuildContext context) {
    final bloc = BlocProvider.of<BookingBloc>(context);
    final text = Theme.of(context).textTheme;

    return BlocListener<BookingState>(
      bloc: bloc,
      listener: (context, state) {
        if (state.booked case final booked?) Navigator.of(context).pop(booked);
      },
      child: BlocBuilder<BookingState>(
        bloc: bloc,
        builder: (context, state) => Scaffold(
          appBar: AppTopBar(title: widget.staff ? 'Agendar cita' : 'Reservar'),
          body: state.loading
              ? const Center(child: CircularProgressIndicator())
              : PageBody(
                  children: [
                    if (widget.staff) ...[
                      Text('Cliente', style: text.titleLarge),
                      _CustomerPicker(
                        selected: state.customer,
                        onChanged: (c) => bloc.add(BookingCustomerChosen(c)),
                        guestName: _guestName,
                        guestPhone: _guestPhone,
                        fields: state.fields,
                      ),
                    ],
                    Text('¿Qué te vas a hacer?', style: text.titleLarge),
                    Text(
                      'Puedes reservar para otras personas: agrega una por cada servicio.',
                      style: text.bodySmall?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant),
                    ),
                    for (final (i, item) in state.items.indexed)
                      _ItemCard(
                        key: ValueKey(item.key),
                        item: item,
                        index: i,
                        state: state,
                        removable: state.items.length > 1,
                      ),
                    AppButton.outlined(
                      label: 'Agregar otra persona o servicio',
                      icon: Icons.add,
                      onPressed: () => bloc.add(const BookingItemAdded()),
                    ),
                    Text('¿Qué día?', style: text.titleLarge),
                    AppTextField(
                      key: ValueKey(state.day),
                      label: 'Día',
                      readOnly: true,
                      controller: TextEditingController(
                        text: state.day == null ? '' : formatLongDay(state.day!, utc: false),
                      ),
                      suffix: const Icon(Icons.calendar_today_outlined),
                      error: state.fields['date'],
                      onTap: () => _pickDay(bloc),
                    ),
                    _Slots(state: state, onChosen: (slot) => bloc.add(BookingSlotChosen(slot))),
                    AppTextField(label: 'Notas para el local', hint: 'Opcional', controller: _notes, maxLength: 500),
                    if (!widget.staff)
                      DropdownButtonFormField<PaymentMethod?>(
                        initialValue: _payment,
                        isExpanded: true,
                        decoration: const InputDecoration(labelText: '¿Cómo piensas pagar?'),
                        items: const [
                          DropdownMenuItem(child: Text('Lo decido después')),
                          DropdownMenuItem(value: PaymentMethod.cash, child: Text('En el local, en efectivo')),
                          DropdownMenuItem(value: PaymentMethod.online, child: Text('En línea (PSE, Nequi, tarjeta)')),
                        ],
                        onChanged: (m) => setState(() => _payment = m),
                      ),
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        Text('Total', style: text.titleMedium),
                        Text(formatMoney(state.total), style: text.titleLarge),
                      ],
                    ),
                    if (state.error case final error?) MessageBanner(error),
                    AppButton(
                      label: widget.staff ? 'Agendar' : 'Reservar',
                      loading: state.submitting,
                      onPressed: () => bloc.add(
                        BookingSubmitted(
                          notes: _notes.text,
                          guestName: _guestName.text,
                          guestPhone: _guestPhone.text,
                          paymentMethod: _payment,
                        ),
                      ),
                    ),
                  ],
                ),
        ),
      ),
    );
  }
}

/// Una persona: para quién, el servicio, sus extras y la manicurista.
class _ItemCard extends StatefulWidget {
  const _ItemCard({super.key, required this.item, required this.index, required this.state, required this.removable});

  final ItemDraft item;
  final int index;
  final BookingState state;
  final bool removable;

  @override
  State<_ItemCard> createState() => _ItemCardState();
}

class _ItemCardState extends State<_ItemCard> {
  late final _person = TextEditingController(text: widget.item.person);

  @override
  void dispose() {
    _person.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final bloc = BlocProvider.of<BookingBloc>(context);
    final item = widget.item;
    final fields = widget.state.fields;
    final text = Theme.of(context).textTheme;
    String? field(String name) => fields['items.${widget.index}.$name'];
    final able = widget.state.ableFor(item);

    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 12,
          children: [
            Row(
              children: [
                Expanded(child: Text(item.detail?.card.name ?? 'Servicio', style: text.titleMedium)),
                if (widget.removable)
                  IconButton(
                    tooltip: 'Quitar',
                    icon: const Icon(Icons.close),
                    onPressed: () => bloc.add(BookingItemRemoved(item.key)),
                  ),
              ],
            ),
            AppTextField(
              label: '¿Para quién?',
              controller: _person,
              maxLength: 60,
              textCapitalization: TextCapitalization.words,
              error: field('person_name'),
              onChanged: (value) => bloc.add(BookingPersonChanged(item.key, value)),
            ),
            DropdownButtonFormField<String>(
              initialValue: item.detail?.card.id,
              isExpanded: true,
              decoration: InputDecoration(labelText: 'Servicio', errorText: field('service_id') ?? field('extra_ids')),
              items: [
                for (final s in widget.state.services)
                  DropdownMenuItem(
                    value: s.id,
                    child: Text('${s.name} · ${formatMoney(s.finalPrice)}', overflow: TextOverflow.ellipsis),
                  ),
              ],
              onChanged: (id) {
                if (id != null) bloc.add(BookingServiceChosen(item.key, id));
              },
            ),
            if (item.detail case ServiceDetail(:final extras) when extras.isNotEmpty) ...[
              Text(
                'Extras (puede tener costo adicional)',
                style: text.bodySmall?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant),
              ),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  for (final extra in extras)
                    FilterChip(
                      label: Text('${extra.name} +${formatMoney(extra.price)}'),
                      tooltip: formatDuration(extra.durationMin),
                      selected: item.extraIds.contains(extra.extraId),
                      onSelected: (_) => bloc.add(BookingExtraToggled(item.key, extra.extraId)),
                    ),
                ],
              ),
            ],
            if (item.detail != null)
              DropdownButtonFormField<String?>(
                key: ValueKey('${item.key}-${item.employeeId}-${able.length}'),
                initialValue: item.employeeId,
                isExpanded: true,
                decoration: InputDecoration(labelText: 'Manicurista', errorText: field('employee_id')),
                items: [
                  const DropdownMenuItem(child: Text('Cualquiera disponible')),
                  for (final m in able) DropdownMenuItem(value: m.id, child: Text(m.name)),
                ],
                onChanged: (id) => bloc.add(BookingEmployeeChosen(item.key, id)),
              ),
          ],
        ),
      ),
    );
  }
}

/// Los horarios del día, o por qué no hay.
class _Slots extends StatelessWidget {
  const _Slots({required this.state, required this.onChosen});

  final BookingState state;
  final ValueChanged<Slot> onChosen;

  @override
  Widget build(BuildContext context) {
    final muted = Theme.of(context).textTheme.bodyMedium
        ?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant);
    if (state.searching) return const Center(child: CircularProgressIndicator());
    final day = state.availability;
    final message = switch (day) {
      _ when state.day == null => 'Elige un día para ver los horarios.',
      _ when !state.ready => 'Elige el servicio de cada persona.',
      null => '',
      AvailabilityDay(closed: true, slots: [], :final closure) =>
        'Ese día estamos cerrados${closure == null ? '' : ' ($closure)'}. Si lo necesitas, escríbenos por WhatsApp.',
      AvailabilityDay(slots: []) => 'No hay horarios ese día para lo que elegiste. Prueba otro día u otra manicurista.',
      _ => null,
    };
    if (message != null) return Text(message, style: muted);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      spacing: 8,
      children: [
        if (day!.closed) MessageBanner('El local cierra ese día${day.closure == null ? '' : ' (${day.closure})'}.'),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            for (final slot in day.slots)
              ChoiceChip(
                label: Text(formatClock(slot.startsAt)),
                tooltip: [for (final p in slot.items) '${formatClock(p.startsAt)} con ${p.employeeName}'].join('\n'),
                selected: state.slot == slot,
                onSelected: (_) => onChosen(slot),
              ),
          ],
        ),
        if (state.slot case final slot?)
          Text(
            [for (final p in slot.items) '${formatClock(p.startsAt)} con ${p.employeeName}'].join(' · '),
            style: muted,
          ),
      ],
    );
  }
}

/// Solo del personal: busca un cliente registrado, o usa nombre y teléfono
/// de alguien sin cuenta.
class _CustomerPicker extends StatefulWidget {
  const _CustomerPicker({
    required this.selected,
    required this.onChanged,
    required this.guestName,
    required this.guestPhone,
    required this.fields,
  });

  final Customer? selected;
  final ValueChanged<Customer?> onChanged;
  final TextEditingController guestName;
  final TextEditingController guestPhone;
  final Map<String, String> fields;

  @override
  State<_CustomerPicker> createState() => _CustomerPickerState();
}

class _CustomerPickerState extends State<_CustomerPicker> {
  final _query = TextEditingController();
  var _results = const <Customer>[];
  Timer? _debounce;

  @override
  void dispose() {
    _debounce?.cancel();
    _query.dispose();
    super.dispose();
  }

  void _search(String q) {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 350), () async {
      try {
        final found = q.trim().length < 2 ? const <Customer>[] : await AppDeps.of(context).agendaAdminApi.customers(q);
        if (mounted) setState(() => _results = found);
      } on Object catch (e) {
        if (mounted) showMessage(context, errorMessage(e));
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    if (widget.selected case final customer?) {
      return Card(
        margin: EdgeInsets.zero,
        child: ListTile(
          leading: const Icon(Icons.person_outline),
          title: Text(customer.name),
          subtitle: Text('${customer.phone} · ${customer.email}'),
          trailing: IconButton(
            tooltip: 'Cambiar cliente',
            icon: const Icon(Icons.close),
            onPressed: () => widget.onChanged(null),
          ),
        ),
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 12,
      children: [
        AppTextField(
          label: 'Buscar cliente registrado',
          hint: 'Nombre, correo o teléfono',
          controller: _query,
          suffix: const Icon(Icons.search),
          onChanged: _search,
        ),
        for (final customer in _results)
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.person_outline),
            title: Text(customer.name),
            subtitle: Text(customer.phone),
            onTap: () {
              _query.clear();
              setState(() => _results = const []);
              widget.onChanged(customer);
            },
          ),
        Text('O, si no tiene cuenta:', style: Theme.of(context).textTheme.bodySmall),
        AppTextField(
          label: 'Nombre del cliente',
          controller: widget.guestName,
          maxLength: 120,
          textCapitalization: TextCapitalization.words,
          error: widget.fields['customer_name'],
        ),
        AppTextField(
          label: 'Teléfono',
          controller: widget.guestPhone,
          keyboardType: TextInputType.phone,
          error: widget.fields['customer_phone'],
        ),
      ],
    );
  }
}
