import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/bloc/bloc_provider.dart';
import '../../../core/bloc/bloc_widgets.dart';
import '../../../core/deps.dart';
import '../../appointments/appointment_changes.dart';
import '../../appointments/appointment_widgets.dart';
import '../../booking/booking_page.dart';
import '../../messages/chat_widgets.dart';
import '../../messages/conversation_page.dart';
import '../accounts/accounts_page.dart';
import '../widgets/dashboard_views.dart';
import 'agenda_bloc.dart';
import 'item_closure.dart';

/// Hoy en la hora del local, sin hora.
DateTime _today() {
  final now = toLocal(DateTime.now());
  return DateTime(now.year, now.month, now.day);
}

/// La agenda del día: cada cita con sus ítems y lo que se puede hacer con
/// cada uno. Las que pasaron el plazo para confirmar salen marcadas.
class AgendaPage extends StatelessWidget {
  const AgendaPage({super.key, this.day});

  /// El día que abre (fecha de pared del local); `null` = hoy. Un aviso de
  /// una cita abre la agenda en su día.
  final DateTime? day;

  @override
  Widget build(BuildContext context) => BlocProvider(
    create: () => AgendaBloc(AppDeps.of(context).agendaAdminApi, day ?? _today()),
    child: const _AgendaView(),
  );
}

class _AgendaView extends StatelessWidget {
  const _AgendaView();

  @override
  Widget build(BuildContext context) {
    final bloc = BlocProvider.of<AgendaBloc>(context);

    return BlocListener<AgendaState>(
      bloc: bloc,
      listener: (context, state) {
        if (state case AgendaLoaded(:final notice?)) showMessage(context, notice);
      },
      child: BlocBuilder<AgendaState>(
        bloc: bloc,
        builder: (context, state) {
          final day = state.day;
          void go(DateTime to) => bloc.add(AgendaRequested(to));

          return Scaffold(
            appBar: AppTopBar(
              title: 'Agenda',
              showMenu: true,
              actions: [
                IconButton(
                  tooltip: 'Recargar',
                  icon: const Icon(Icons.refresh),
                  onPressed: () => bloc.add(AgendaRequested(day)),
                ),
              ],
              bottom: PreferredSize(
                preferredSize: const Size.fromHeight(48),
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    IconButton(
                      tooltip: 'Día anterior',
                      icon: const Icon(Icons.chevron_left),
                      onPressed: () => go(day.subtract(const Duration(days: 1))),
                    ),
                    Flexible(
                      child: TextButton(
                        onPressed: () async {
                          final picked = await showDatePicker(
                            context: context,
                            initialDate: day,
                            firstDate: day.subtract(const Duration(days: 365)),
                            lastDate: day.add(const Duration(days: 365)),
                          );
                          if (picked != null) go(picked);
                        },
                        child: Text(
                          day == _today() ? 'Hoy, ${formatLongDay(day, utc: false)}' : formatLongDay(day, utc: false),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ),
                    IconButton(
                      tooltip: 'Día siguiente',
                      icon: const Icon(Icons.chevron_right),
                      onPressed: () => go(day.add(const Duration(days: 1))),
                    ),
                  ],
                ),
              ),
            ),
            floatingActionButton: userCan(context, 'appointments.create')
                ? FloatingActionButton.extended(
                    icon: const Icon(Icons.add),
                    label: const Text('Agendar'),
                    onPressed: () async {
                      final booked = await BookingPage.open(context, staff: true);
                      if (booked == null) return;
                      final local = toLocal(booked.startsAt);
                      go(DateTime(local.year, local.month, local.day));
                    },
                  )
                : null,
            body: switch (state) {
              AgendaLoading() => const Center(child: CircularProgressIndicator()),
              AgendaFailed(:final message) => FailureView(message: message, onRetry: () => go(day)),
              AgendaLoaded(appointments: []) => const EmptyView(
                icon: Icons.event_available_outlined,
                message: 'No hay citas este día.',
              ),
              AgendaLoaded(:final appointments, :final error) => PageBody(
                spacing: 12,
                children: [
                  if (error != null) MessageBanner(error),
                  for (final a in appointments) _AppointmentCard(a),
                  const SizedBox(height: 64),
                ],
              ),
            },
          );
        },
      ),
    );
  }
}

class _AppointmentCard extends StatelessWidget {
  const _AppointmentCard(this.appointment);

  final Appointment appointment;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final muted = text.bodySmall?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant);
    final user = currentUser(context);
    final manages = userCan(context, 'appointments.update');

    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 12,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 8,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    spacing: 2,
                    children: [
                      Text(
                        '${formatClock(appointment.startsAt)} – ${formatClock(appointment.endsAt)}',
                        style: text.titleMedium,
                      ),
                      Text(
                        [
                          appointment.customerName,
                          ?appointment.customerPhone,
                          if (appointment.userId == null) 'sin cuenta',
                        ].join(' · '),
                        style: muted,
                      ),
                      if (appointment.notes.isNotEmpty) Text('Notas: ${appointment.notes}', style: muted),
                      const SizedBox(height: 4),
                      Wrap(
                        spacing: 6,
                        runSpacing: 6,
                        children: [
                          AppointmentStatusChip(appointment.status),
                          if (appointment.isOverdue(DateTime.now()))
                            const StatusChip(label: 'Sin confirmar a tiempo', tone: StatusTone.error),
                          if (appointment.pendingAccounts > 0)
                            StatusChip(
                              label: appointment.pendingAccounts == 1
                                  ? 'Debe 1 cuenta'
                                  : 'Debe ${appointment.pendingAccounts} cuentas',
                              tone: StatusTone.warning,
                            ),
                        ],
                      ),
                    ],
                  ),
                ),
                _CustomerContact(appointment),
              ],
            ),
            for (final item in appointment.items) ...[
              const Divider(height: 1),
              AppointmentItemTile(
                item,
                trailing: _ItemActions(item: item, own: item.employeeId == user?.id, manages: manages),
              ),
            ],
            for (final request in appointment.pendingRequests) ...[
              const Divider(height: 1),
              RequestTile(
                request,
                appointment: appointment,
                trailing:
                    manages || appointment.items.any((i) => request.itemIds.contains(i.id) && i.employeeId == user?.id)
                    ? _RequestActions(appointment: appointment, request: request)
                    : null,
              ),
            ],
            if (manages && appointment.changeableItems.isNotEmpty)
              Align(
                alignment: Alignment.centerRight,
                child: AppButton.text(
                  label: 'Cancelar cita',
                  icon: Icons.event_busy_outlined,
                  onPressed: () async {
                    final bloc = BlocProvider.of<AgendaBloc>(context);
                    final scope = await pickScope(context, appointment, title: '¿Qué cancelas?');
                    if (scope == null || !context.mounted) return;
                    final reason = await askText(
                      context,
                      title: 'Cancelar cita',
                      message: 'Le avisamos a ${appointment.customerName} con este motivo.',
                      label: 'Motivo',
                      action: 'Cancelar cita',
                    );
                    if (reason == null || !context.mounted) return;
                    final (cancelled, gift) = await askGift(context);
                    if (cancelled) return;
                    bloc.add(AgendaAppointmentCancelled(appointment, scope, reason: reason, gift: gift));
                  },
                ),
              ),
            if (appointment.accountId != null ||
                appointment.items.any((i) => i.status == AppointmentStatus.completed && i.employeeId == user?.id) ||
                (manages && appointment.items.any((i) => i.status != AppointmentStatus.rejected)))
              Align(
                alignment: Alignment.centerRight,
                child: AppButton.text(
                  label: appointment.accountId == null ? 'Abrir cuenta' : 'Ver cuenta',
                  icon: Icons.receipt_long_outlined,
                  onPressed: () async {
                    try {
                      final account = await AppDeps.of(context).billingAdminApi.accountOf(appointment.id);
                      if (context.mounted) await StaffAccountPage.open(context, account.id, account: account);
                    } on Object catch (e) {
                      if (context.mounted) showMessage(context, errorMessage(e));
                    }
                  },
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// Los botones de un ítem: los cambios de estado que le tocan a quien lo
/// atiende (o al encargado) y reasignar, que es del encargado.
class _ItemActions extends StatelessWidget {
  const _ItemActions({required this.item, required this.own, required this.manages});

  final AppointmentItem item;
  final bool own;
  final bool manages;

  @override
  Widget build(BuildContext context) {
    final bloc = BlocProvider.of<AgendaBloc>(context);
    final next = own || manages ? item.status.next : const <AppointmentStatus>[];
    final reassign = manages && item.status.movable;
    if (next.isEmpty && !reassign) return const SizedBox.shrink();

    Future<void> change(AppointmentStatus status) async {
      if (status == AppointmentStatus.rejected) {
        final reason = await _askReason(context);
        if (reason != null) bloc.add(AgendaItemStatusChanged(item, status, reason: reason));
        return;
      }
      if (status == AppointmentStatus.completed) {
        final closure = await showDialog<ItemClosure>(
          context: context,
          builder: (_) => ItemClosureDialog(item: item),
        );
        if (closure != null) {
          bloc.add(AgendaItemClosed(item, closure.serviceId, closure.extraIds, closure.adjustments));
        }
        return;
      }
      if (status == AppointmentStatus.noShow &&
          !await confirm(
            context,
            title: 'Marcar que no asistió',
            message: '${item.personName} no llegó a su cita.',
            action: 'Marcar',
          )) {
        return;
      }
      bloc.add(AgendaItemStatusChanged(item, status));
    }

    return Wrap(
      spacing: 8,
      runSpacing: 4,
      alignment: WrapAlignment.end,
      children: [
        for (final status in next)
          status == AppointmentStatus.rejected || status == AppointmentStatus.noShow
              ? AppButton.text(label: status.action, onPressed: () => change(status))
              : AppButton.outlined(label: status.action, expand: false, onPressed: () => change(status)),
        if (reassign)
          AppButton.text(
            label: 'Reasignar',
            icon: Icons.swap_horiz,
            onPressed: () async {
              final result = await showDialog<(String, DateTime?)>(
                context: context,
                builder: (_) => _ReassignDialog(item: item),
              );
              if (result case (final employeeId, final startsAt)) {
                bloc.add(AgendaItemReassigned(item, employeeId, startsAt: startsAt));
              }
            },
          ),
      ],
    );
  }
}

/// Aprobar o rechazar una solicitud del cliente: al aprobar una
/// cancelación se decide el recargo (precargado con el sugerido); al
/// aprobar una reprogramación, el horario.
class _RequestActions extends StatelessWidget {
  const _RequestActions({required this.appointment, required this.request});

  final Appointment appointment;
  final AppointmentRequest request;

  Future<void> _approve(BuildContext context) async {
    final bloc = BlocProvider.of<AgendaBloc>(context);
    if (request.kind == RequestKind.reschedule) {
      final startsAt = await pickDateTime(context, initial: request.preferredStartsAt ?? appointment.startsAt);
      if (startsAt == null || !context.mounted) return;
      final note = await askText(
        context,
        title: 'Reprogramar',
        message: 'Queda el ${formatLongDay(startsAt)}, ${formatClock(startsAt)}, confirmada.',
        label: 'Mensaje para el cliente',
        hint: 'Opcional',
        action: 'Aprobar',
      );
      if (note == null) return;
      bloc.add(AgendaRequestDecided(request, approve: true, note: note, startsAt: startsAt));
      return;
    }
    final result = await showDialog<(int, String)>(
      context: context,
      builder: (_) => _SurchargeDialog(suggested: request.suggestedSurcharge),
    );
    if (result case (final surcharge, final note)) {
      bloc.add(AgendaRequestDecided(request, approve: true, note: note, surcharge: surcharge));
    }
  }

  Future<void> _reject(BuildContext context) async {
    final bloc = BlocProvider.of<AgendaBloc>(context);
    final note = await askText(
      context,
      title: 'Rechazar solicitud',
      message: 'La cita sigue en pie.',
      label: 'Mensaje para el cliente',
      hint: 'Opcional',
      action: 'Rechazar',
    );
    if (note != null) bloc.add(AgendaRequestDecided(request, approve: false, note: note));
  }

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: 8,
    children: [
      AppButton.outlined(label: 'Aprobar', expand: false, onPressed: () => _approve(context)),
      AppButton.text(label: 'Rechazar', onPressed: () => _reject(context)),
    ],
  );
}

/// El recargo por cancelar tarde (en pesos, 0 = sin recargo) y el mensaje.
class _SurchargeDialog extends StatefulWidget {
  const _SurchargeDialog({required this.suggested});

  final int suggested;

  @override
  State<_SurchargeDialog> createState() => _SurchargeDialogState();
}

class _SurchargeDialogState extends State<_SurchargeDialog> {
  late final _surcharge = TextEditingController(text: '${widget.suggested}');
  final _note = TextEditingController();

  @override
  void dispose() {
    _surcharge.dispose();
    _note.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Aprobar cancelación'),
    content: SizedBox(
      width: 400,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          AppTextField(
            label: 'Recargo (pesos)',
            helper: 'Sugerido: ${formatMoney(widget.suggested)}. 0 = sin recargo.',
            controller: _surcharge,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
          ),
          AppTextField(label: 'Mensaje para el cliente', hint: 'Opcional', controller: _note, maxLength: 500),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
      AppButton(
        label: 'Aprobar',
        expand: false,
        onPressed: () => Navigator.of(context).pop((int.tryParse(_surcharge.text) ?? 0, _note.text.trim())),
      ),
    ],
  );
}

/// Pide el motivo del rechazo; `null` si se canceló.
Future<String?> _askReason(BuildContext context) {
  final reason = TextEditingController();
  return showDialog<String>(
    context: context,
    builder: (context) => AlertDialog(
      title: const Text('Rechazar'),
      content: SizedBox(
        width: 400,
        child: AppTextField(label: 'Motivo', hint: 'El cliente lo ve', controller: reason, maxLength: 300),
      ),
      actions: [
        AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
        AppButton(label: 'Rechazar', expand: false, onPressed: () => Navigator.of(context).pop(reason.text.trim())),
      ],
    ),
  ).whenComplete(reason.dispose);
}

/// Elige otra manicurista (que haga el servicio) y, si se quiere, otra hora.
class _ReassignDialog extends StatefulWidget {
  const _ReassignDialog({required this.item});

  final AppointmentItem item;

  @override
  State<_ReassignDialog> createState() => _ReassignDialogState();
}

class _ReassignDialogState extends State<_ReassignDialog> {
  late final Future<List<Manicurist>> _manicurists = AppDeps.of(context).bookingApi.manicurists();
  String? _employeeId;
  late var _startsAt = widget.item.startsAt;

  @override
  Widget build(BuildContext context) {
    final item = widget.item;
    return AlertDialog(
      title: const Text('Reasignar'),
      content: SizedBox(
        width: 400,
        child: FutureBuilder(
          future: _manicurists,
          builder: (context, snapshot) {
            if (snapshot.hasError) return Text(errorMessage(snapshot.error!));
            final all = snapshot.data;
            if (all == null) return const Center(child: CircularProgressIndicator());
            final able = all.where((m) => m.canDo(item.serviceId, item.extras.map((e) => e.extraId))).toList();
            return Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              spacing: 12,
              children: [
                Text('${item.serviceName} de ${item.personName}'),
                DropdownButtonFormField<String>(
                  initialValue: _employeeId,
                  decoration: const InputDecoration(labelText: 'Manicurista'),
                  items: [for (final m in able) DropdownMenuItem(value: m.id, child: Text(m.name))],
                  onChanged: (id) => setState(() => _employeeId = id),
                ),
                OutlinedButton.icon(
                  icon: const Icon(Icons.schedule),
                  label: Text('Hora: ${formatClock(_startsAt)}'),
                  onPressed: () async {
                    final local = toLocal(_startsAt);
                    final time = await showTimePicker(
                      context: context,
                      initialTime: TimeOfDay(hour: local.hour, minute: local.minute),
                    );
                    if (time == null) return;
                    setState(
                      () => _startsAt = fromLocal(DateTime(local.year, local.month, local.day, time.hour, time.minute)),
                    );
                  },
                ),
              ],
            );
          },
        ),
      ),
      actions: [
        AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
        AppButton(
          label: 'Reasignar',
          expand: false,
          onPressed: _employeeId == null
              ? null
              : () => Navigator.of(context).pop((_employeeId!, _startsAt == item.startsAt ? null : _startsAt)),
        ),
      ],
    );
  }
}

/// Escribirle al cliente por el chat (si tiene cuenta), llamarle o
/// escribirle por WhatsApp.
class _CustomerContact extends StatelessWidget {
  const _CustomerContact(this.appointment);

  final Appointment appointment;

  Future<void> _chat(BuildContext context, String customerId) async {
    try {
      final conversation = await AppDeps.of(context).chatApi.withCustomer(customerId);
      if (context.mounted) await ConversationPage.open(context, conversation.id, conversation: conversation);
    } on ApiException catch (e) {
      if (context.mounted) showMessage(context, errorMessage(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final customerId = appointment.userId;
    final phone = appointment.customerPhone ?? '';
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (customerId != null && userCan(context, 'conversations.viewAny'))
          IconButton(
            tooltip: 'Mensaje',
            icon: const Icon(Icons.forum_outlined),
            onPressed: () => _chat(context, customerId),
          ),
        if (phone.isNotEmpty) ContactButtons(phone: phone),
      ],
    );
  }
}
