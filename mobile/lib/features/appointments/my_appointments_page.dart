import 'package:flutter/material.dart';
import 'package:client/client.dart';
import 'package:shared/shared.dart';

import '../../components/app_button.dart';
import '../../components/app_top_bar.dart';
import '../../components/page_body.dart';
import '../../core/deps.dart';
import '../accounts/my_accounts_page.dart';
import '../booking/booking_page.dart';
import '../dashboard/widgets/dashboard_views.dart';
import 'appointment_changes.dart';
import 'appointment_widgets.dart';

/// Mis citas: las próximas (la más cercana primero) y las anteriores.
class MyAppointmentsPage extends StatefulWidget {
  const MyAppointmentsPage({super.key});

  @override
  State<MyAppointmentsPage> createState() => _MyAppointmentsPageState();
}

class _MyAppointmentsPageState extends State<MyAppointmentsPage> {
  late Future<List<Appointment>> _appointments = _load();

  Future<List<Appointment>> _load() => AppDeps.of(context).bookingApi.appointments();

  void _reload() => setState(() {
    _appointments = _load();
  });

  Future<void> _book() async {
    final booked = await BookingPage.open(context, person: currentUser(context)?.name.split(' ').first ?? '');
    if (booked == null || !mounted) return;
    showMessage(context, 'Tu cita quedó apartada. La manicurista la confirma pronto.');
    _reload();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Mis citas', showMenu: true),
    floatingActionButton: FloatingActionButton.extended(
      icon: const Icon(Icons.add),
      label: const Text('Reservar'),
      onPressed: _book,
    ),
    body: FutureBuilder(
      future: _appointments,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
        AsyncSnapshot(data: []) => const EmptyView(
          icon: Icons.calendar_month_outlined,
          message: 'Todavía no tienes citas. Reserva la primera.',
        ),
        AsyncSnapshot(:final data?) => RefreshIndicator(onRefresh: () async => _reload(), child: _list(context, data)),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );

  Widget _list(BuildContext context, List<Appointment> all) {
    final now = DateTime.now();
    bool upcoming(Appointment a) =>
        a.endsAt.isAfter(now) &&
        const [AppointmentStatus.pending, AppointmentStatus.confirmed, AppointmentStatus.inProgress].contains(a.status);
    final next = all.where(upcoming).toList().reversed;
    final past = all.where((a) => !upcoming(a));
    final text = Theme.of(context).textTheme;

    return PageBody(
      spacing: 12,
      children: [
        Text('Próximas', style: text.titleLarge),
        if (next.isEmpty) Text('No tienes citas por delante.', style: text.bodyLarge),
        for (final a in next) _AppointmentCard(a, onReturn: _reload),
        if (past.isNotEmpty) ...[
          const SizedBox(height: 8),
          Text('Anteriores', style: text.titleLarge),
          for (final a in past) _AppointmentCard(a, onReturn: _reload),
        ],
        const SizedBox(height: 64),
      ],
    );
  }
}

class _AppointmentCard extends StatelessWidget {
  const _AppointmentCard(this.appointment, {required this.onReturn});

  final Appointment appointment;

  /// Al volver del detalle: pudo cancelarla o moverla.
  final VoidCallback onReturn;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () async {
          await Navigator.of(context)
              .push(MaterialPageRoute<void>(builder: (_) => AppointmentDetailPage(appointment: appointment)));
          onReturn();
        },
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            spacing: 8,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(formatLongDay(appointment.startsAt), style: text.titleMedium),
                        Text('${formatClock(appointment.startsAt)} – ${formatClock(appointment.endsAt)}'),
                      ],
                    ),
                  ),
                  AppointmentStatusChip(appointment.status),
                ],
              ),
              for (final item in appointment.items)
                Text('${item.serviceName} · ${item.personName} con ${item.employeeName}', style: text.bodyMedium),
              Text(formatMoney(appointment.total), style: text.titleMedium),
            ],
          ),
        ),
      ),
    );
  }
}

/// El detalle de una cita del cliente: sus servicios, el total y, mientras
/// no haya empezado, cancelar o reprogramar (solo dentro del plazo; fuera,
/// como solicitud).
class AppointmentDetailPage extends StatefulWidget {
  const AppointmentDetailPage({super.key, required this.appointment});

  final Appointment appointment;

  @override
  State<AppointmentDetailPage> createState() => _AppointmentDetailPageState();
}

class _AppointmentDetailPageState extends State<AppointmentDetailPage> {
  late var _appointment = widget.appointment;
  var _busy = false;

  BookingApi get _api => AppDeps.of(context).bookingApi;

  Future<void> _run(Future<Appointment> Function() change, String done) async {
    setState(() => _busy = true);
    try {
      final updated = await change();
      if (!mounted) return;
      setState(() => _appointment = updated);
      showMessage(context, done);
    } on ApiException catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _cancel() async {
    final a = _appointment;
    final scope = await pickScope(context, a, title: '¿Qué quieres cancelar?');
    if (scope == null || !mounted) return;
    final onTime = a.canChangeNow(DateTime.now());
    final reason = await askText(
      context,
      title: onTime ? 'Cancelar' : 'Solicitar cancelación',
      message: onTime
          ? 'Se libera el horario al momento.'
          : 'Ya pasó el plazo para cancelar sola. El spa revisa tu solicitud y puede cobrar un recargo.',
      label: 'Motivo',
      hint: onTime ? 'Opcional' : '',
      action: onTime ? 'Cancelar cita' : 'Enviar solicitud',
      required: !onTime,
    );
    if (reason == null) return;
    await _run(
      () => _api.cancel(a.id, itemIds: scope, reason: reason),
      onTime ? 'Cancelamos tu cita.' : 'Enviamos tu solicitud. Te avisamos cuando la revisemos.',
    );
  }

  Future<void> _reschedule() async {
    final a = _appointment;
    final scope = await pickScope(context, a, title: '¿Qué quieres reprogramar?');
    if (scope == null || !mounted) return;
    if (!a.canChangeNow(DateTime.now())) {
      final preferred = await pickDateTime(context, initial: a.startsAt);
      if (preferred == null || !mounted) return;
      final reason = await askText(
        context,
        title: 'Solicitar otro horario',
        message:
            'Ya pasó el plazo para moverla sola. Pedimos ${formatLongDay(preferred)}, ${formatClock(preferred)}; '
            'el spa confirma o te contacta.',
        label: 'Motivo',
        action: 'Enviar solicitud',
        required: true,
      );
      if (reason == null) return;
      await _run(
        () => _api.reschedule(a.id, itemIds: scope, startsAt: preferred, reason: reason),
        'Enviamos tu solicitud. Te avisamos cuando la revisemos.',
      );
      return;
    }
    final slot = await showModalBottomSheet<DateTime>(
      context: context,
      showDragHandle: true,
      isScrollControlled: true,
      builder: (_) => _RescheduleSheet(appointment: a, itemIds: scope),
    );
    if (slot == null) return;
    await _run(
      () => _api.reschedule(a.id, itemIds: scope, startsAt: slot),
      'Movimos tu cita. La manicurista la confirma pronto.',
    );
  }

  /// La cuenta de la cita (la genera si falta, para pagar por adelantado).
  Future<void> _openAccount() async {
    final api = AppDeps.of(context).billingApi;
    try {
      final account = switch (_appointment.accountId) {
        final id? => await api.account(id),
        null => await api.prepay(_appointment.id),
      };
      if (mounted) await AccountDetailPage.open(context, account);
    } on Object catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final appointment = _appointment;
    final text = Theme.of(context).textTheme;
    final changeable = appointment.changeableItems.isNotEmpty && appointment.pendingRequests.isEmpty;
    final onTime = appointment.canChangeNow(DateTime.now());
    return Scaffold(
      appBar: const AppTopBar(title: 'Tu cita'),
      body: PageBody(
        children: [
          Card(
            margin: EdgeInsets.zero,
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 8,
                children: [
                  Text(formatLongDay(appointment.startsAt), style: text.headlineSmall),
                  Text('${formatClock(appointment.startsAt)} – ${formatClock(appointment.endsAt)}'),
                  AppointmentStatusChip(appointment.status),
                  if (appointment.status == AppointmentStatus.pending)
                    const Text('Tu horario ya está apartado. Te avisamos cuando la manicurista confirme.'),
                ],
              ),
            ),
          ),
          for (final item in appointment.items)
            Card(
              margin: EdgeInsets.zero,
              child: Padding(padding: const EdgeInsets.all(16), child: AppointmentItemTile(item)),
            ),
          if (appointment.notes.isNotEmpty) Text('Notas: ${appointment.notes}'),
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text('Total', style: text.titleMedium),
              Text(formatMoney(appointment.total), style: text.titleLarge),
            ],
          ),
          if (appointment.accountId != null || (changeable && appointment.paymentMethod == PaymentMethod.online))
            AppButton(
              label: appointment.accountId == null ? 'Pagar por adelantado' : 'Ver cuenta',
              icon: Icons.receipt_long_outlined,
              onPressed: _busy ? null : _openAccount,
            )
          else if (changeable)
            AppButton.text(label: 'Pagar por adelantado', expand: true, onPressed: _busy ? null : _openAccount),
          for (final request in appointment.requests)
            Card(
              margin: EdgeInsets.zero,
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: RequestTile(request, appointment: appointment),
              ),
            ),
          if (changeable) ...[
            Text(
              onTime
                  ? 'Puedes cancelar o reprogramar hasta el ${formatLongDay(appointment.changeUntil!)}, '
                        '${formatClock(appointment.changeUntil!)}.'
                  : 'Ya pasó el plazo para cambiarla sola: envía una solicitud y el spa te responde.',
              style: text.bodyMedium,
            ),
            AppButton.outlined(
              label: onTime ? 'Reprogramar' : 'Solicitar otro horario',
              icon: Icons.event_repeat,
              onPressed: _busy ? null : _reschedule,
            ),
            AppButton.text(
              label: onTime ? 'Cancelar cita' : 'Solicitar cancelación',
              icon: Icons.event_busy_outlined,
              expand: true,
              onPressed: _busy ? null : _cancel,
            ),
          ],
        ],
      ),
    );
  }
}

/// Elige día y uno de los horarios libres para mover la cita; responde la
/// hora elegida.
class _RescheduleSheet extends StatefulWidget {
  const _RescheduleSheet({required this.appointment, required this.itemIds});

  final Appointment appointment;
  final List<String> itemIds;

  @override
  State<_RescheduleSheet> createState() => _RescheduleSheetState();
}

class _RescheduleSheetState extends State<_RescheduleSheet> {
  late var _day = () {
    final local = toLocal(widget.appointment.startsAt);
    return DateTime(local.year, local.month, local.day);
  }();
  late Future<AvailabilityDay> _slots = _load();

  Future<AvailabilityDay> _load() =>
      AppDeps.of(context).bookingApi.rescheduleSlots(widget.appointment.id, _day, itemIds: widget.itemIds);

  Future<void> _pickDay() async {
    final now = toLocal(DateTime.now());
    final picked = await showDatePicker(
      context: context,
      initialDate: _day.isBefore(now) ? now : _day,
      firstDate: DateTime(now.year, now.month, now.day),
      lastDate: now.add(const Duration(days: 365)),
    );
    if (picked == null) return;
    setState(() {
      _day = picked;
      _slots = _load();
    });
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(24, 0, 24, 24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 12,
          children: [
            Text('Nuevo horario', style: text.titleLarge),
            OutlinedButton.icon(
              icon: const Icon(Icons.calendar_today_outlined),
              label: Text(formatLongDay(_day, utc: false)),
              onPressed: _pickDay,
            ),
            FutureBuilder(
              future: _slots,
              builder: (context, snapshot) => switch (snapshot) {
                AsyncSnapshot(hasError: true, :final error) => Text(errorMessage(error!)),
                AsyncSnapshot(:final data?) when data.closed => Text('Ese día estamos cerrados: ${data.closure ?? ''}'),
                AsyncSnapshot(:final data?) when data.slots.isEmpty => const Text(
                  'No hay horarios ese día. Prueba otro.',
                ),
                AsyncSnapshot(:final data?) => Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    for (final slot in data.slots)
                      ActionChip(
                        label: Text(formatClock(slot.startsAt)),
                        onPressed: () => Navigator.of(context).pop(slot.startsAt),
                      ),
                  ],
                ),
                _ => const Center(child: CircularProgressIndicator()),
              },
            ),
          ],
        ),
      ),
    );
  }
}
