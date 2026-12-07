import 'package:client/client.dart';
import 'package:shared/shared.dart';

import '../../../core/bloc/bloc.dart';
import '../widgets/dashboard_views.dart';

sealed class AgendaEvent {
  const AgendaEvent();
}

/// Carga las citas de [day] (fecha de pared del local).
final class AgendaRequested extends AgendaEvent {
  const AgendaRequested(this.day);

  final DateTime day;
}

final class AgendaItemStatusChanged extends AgendaEvent {
  const AgendaItemStatusChanged(this.item, this.status, {this.reason = ''});

  final AppointmentItem item;
  final AppointmentStatus status;
  final String reason;
}

final class AgendaItemReassigned extends AgendaEvent {
  const AgendaItemReassigned(this.item, this.employeeId, {this.startsAt});

  final AppointmentItem item;
  final String employeeId;
  final DateTime? startsAt;
}

/// El personal cancela [itemIds] (vacío = toda la cita).
final class AgendaAppointmentCancelled extends AgendaEvent {
  const AgendaAppointmentCancelled(this.appointment, this.itemIds, {this.reason = '', this.gift});

  final Appointment appointment;
  final List<String> itemIds;
  final String reason;
  final CompensationGift? gift;
}

/// Se termina un servicio con lo realizado y sus ajustes.
final class AgendaItemClosed extends AgendaEvent {
  const AgendaItemClosed(this.item, this.serviceId, this.extraIds, this.adjustments);

  final AppointmentItem item;
  final String serviceId;
  final List<String> extraIds;
  final List<Adjustment> adjustments;
}

/// Se aprueba o rechaza una solicitud de cancelar o reprogramar.
final class AgendaRequestDecided extends AgendaEvent {
  const AgendaRequestDecided(this.request, {required this.approve, this.note = '', this.surcharge = 0, this.startsAt});

  final AppointmentRequest request;
  final bool approve;
  final String note;
  final int surcharge;
  final DateTime? startsAt;
}

sealed class AgendaState {
  const AgendaState(this.day);

  final DateTime day;
}

final class AgendaLoading extends AgendaState {
  const AgendaLoading(super.day);
}

final class AgendaFailed extends AgendaState {
  const AgendaFailed(super.day, this.message);

  final String message;
}

final class AgendaLoaded extends AgendaState {
  const AgendaLoaded(super.day, this.appointments, {this.error, this.notice});

  final List<Appointment> appointments;
  final String? error;
  final String? notice;
}

/// La agenda de un día. Una manicurista ve solo las citas con algún ítem
/// suyo; el encargado, todas (lo decide el backend).
class AgendaBloc extends Bloc<AgendaEvent, AgendaState> {
  AgendaBloc(this._api, DateTime day) : super(AgendaLoading(day)) {
    add(AgendaRequested(day));
  }

  final AgendaAdminApi _api;

  List<Appointment> get _current => switch (state) {
    AgendaLoaded(:final appointments) => appointments,
    _ => const [],
  };

  @override
  Stream<AgendaState> mapEventToState(AgendaEvent event) async* {
    switch (event) {
      case AgendaRequested(:final day):
        if (state is! AgendaLoaded || state.day != day) yield AgendaLoading(day);
        try {
          yield AgendaLoaded(day, await _api.appointments(day));
        } on Object catch (e) {
          yield AgendaFailed(day, errorMessage(e));
        }
      case AgendaItemStatusChanged(:final item, :final status, :final reason):
        yield* _replace(
          () => _api.setItemStatus(item.id, status, reason: reason),
          '${item.serviceName} de ${item.personName}: ${status.label.toLowerCase()}.',
        );
      case AgendaItemReassigned(:final item, :final employeeId, :final startsAt):
        yield* _replace(
          () => _api.reassignItem(item.id, employeeId, startsAt: startsAt),
          '${item.serviceName} de ${item.personName} quedó reasignado.',
        );
      case AgendaAppointmentCancelled(:final appointment, :final itemIds, :final reason, :final gift):
        yield* _replace(
          () => _api.cancel(appointment.id, itemIds: itemIds, reason: reason, gift: gift),
          'Cancelamos ${itemIds.isEmpty ? 'la cita' : 'lo elegido'} de ${appointment.customerName}. Le avisamos'
          '${gift == null ? '' : ' y le regalamos un código'}.',
        );
      case AgendaItemClosed(:final item, :final serviceId, :final extraIds, :final adjustments):
        yield* _replace(
          () => _api.closeItem(item.id, serviceId: serviceId, extraIds: extraIds, adjustments: adjustments),
          '${item.personName} terminó. La cuenta quedó al día.',
        );
      case AgendaRequestDecided(:final request, :final approve, :final note, :final surcharge, :final startsAt):
        yield* _replace(
          () => _api.decideRequest(request.id, approve: approve, note: note, surcharge: surcharge, startsAt: startsAt),
          approve
              ? 'Aprobaste la solicitud. Le avisamos al cliente.'
              : 'Rechazaste la solicitud. Le avisamos al cliente.',
        );
    }
  }

  /// Hace el cambio y pone la cita que responde el backend en su lugar.
  Stream<AgendaState> _replace(Future<Appointment> Function() change, String notice) async* {
    final day = state.day;
    try {
      final updated = await change();
      yield AgendaLoaded(day, [for (final a in _current) a.id == updated.id ? updated : a], notice: notice);
    } on Object catch (e) {
      yield AgendaLoaded(day, _current, error: errorMessage(e));
    }
  }
}
