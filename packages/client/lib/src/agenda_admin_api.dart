import 'package:shared/shared.dart';

import 'api_client.dart';

/// Agenda del dashboard: citas, personal, bloqueos, cierres y configuración
/// (`/api/admin/...`). Cada ruta revisa su policy en el backend.
class AgendaAdminApi {
  AgendaAdminApi(this._api);

  final ApiClient _api;

  static const _base = '/api/admin';

  /// Las citas que empiezan [day]. Sin `appointments.viewAny`, solo las
  /// propias; [employeeId] filtra por manicurista.
  Future<List<Appointment>> appointments(DateTime day, {String? employeeId}) async {
    final query = Uri(queryParameters: {'date': formatIsoDate(day), 'employee_id': ?employeeId}).query;
    return [
      for (final json in (await _api.get('$_base/appointments?$query')).body! as List<Object?>)
        Appointment.fromJson(json! as Map<String, Object?>),
    ];
  }

  Future<Appointment> appointment(String id) async =>
      Appointment.fromJson((await _api.get('$_base/appointments/$id')).json);

  /// Los horarios como los ve el personal: de 6:00 a 22:00, sin mirar
  /// horario, cierres ni bloqueos.
  Future<AvailabilityDay> availability(DateTime day, List<BookingItem> items) async => AvailabilityDay.fromJson(
    (await _api.post('$_base/availability', {
      'date': formatIsoDate(day),
      'items': [for (final i in items) i.toJson()],
    })).json,
  );

  /// Agenda como personal, para [customer] o para alguien sin cuenta
  /// ([name] y [phone]). Entra confirmada. `409` si una manicurista está ocupada.
  Future<Appointment> book(
    DateTime startsAt,
    List<BookingItem> items, {
    Customer? customer,
    String name = '',
    String phone = '',
    String notes = '',
  }) async => Appointment.fromJson(
    (await _api.post('$_base/appointments', {
      'user_id': customer?.id,
      'customer_name': name.trim(),
      'customer_phone': phone.trim(),
      'starts_at': startsAt.toUtc().toIso8601String(),
      'notes': notes.trim(),
      'items': [for (final i in items) i.toJson()],
    })).json,
  );

  /// Clientes por nombre, correo o teléfono (mínimo 2 letras).
  Future<List<Customer>> customers(String query) async => [
    for (final json
        in (await _api.get('$_base/customers?${Uri(queryParameters: {'q': query}).query}')).body! as List<Object?>)
      Customer.fromJson(json! as Map<String, Object?>),
  ];

  /// Pasa un ítem a [status]; [reason] es el motivo del rechazo. Responde la
  /// cita completa. `409` si no puede pasar desde el estado que tiene.
  Future<Appointment> setItemStatus(String itemId, AppointmentStatus status, {String reason = ''}) async =>
      Appointment.fromJson(
        (await _api.put('$_base/appointment-items/$itemId/status', {
          'status': status.value,
          'reason': reason.trim(),
        })).json,
      );

  /// Cancela como personal [itemIds] (vacío = toda la cita), a cualquier
  /// hora; se avisa al cliente.
  Future<Appointment> cancel(
    String id, {
    List<String> itemIds = const [],
    String reason = '',
    CompensationGift? gift,
  }) async => Appointment.fromJson(
    (await _api.post('$_base/appointments/$id/cancellation', {
      'item_ids': itemIds,
      'reason': reason.trim(),
      'gift': gift?.toJson(),
    })).json,
  );

  /// Cierra un servicio en atención: lo realizado ([serviceId], [extraIds])
  /// y los cargos o descuentos con motivo. Genera o pone al día la cuenta.
  Future<Appointment> closeItem(
    String itemId, {
    required String serviceId,
    required List<String> extraIds,
    List<Adjustment> adjustments = const [],
  }) async => Appointment.fromJson(
    (await _api.put('$_base/appointment-items/$itemId/closure', {
      'service_id': serviceId,
      'extra_ids': extraIds,
      'adjustments': [for (final a in adjustments) a.toJson()],
    })).json,
  );

  /// Aprueba o rechaza una solicitud. Al aprobar una cancelación,
  /// [surcharge] es el recargo en pesos; una reprogramación va a [startsAt]
  /// (o al horario que prefirió el cliente).
  Future<Appointment> decideRequest(
    String requestId, {
    required bool approve,
    String note = '',
    int surcharge = 0,
    DateTime? startsAt,
  }) async => Appointment.fromJson(
    (await _api.put('$_base/appointment-requests/$requestId', {
      'status': approve ? 'approved' : 'rejected',
      'note': note.trim(),
      'surcharge': surcharge,
      if (startsAt != null) 'starts_at': startsAt.toUtc().toIso8601String(),
    })).json,
  );

  /// Mueve un ítem a otra manicurista y, si se da, a otra hora. Queda confirmado.
  Future<Appointment> reassignItem(String itemId, String employeeId, {DateTime? startsAt}) async =>
      Appointment.fromJson(
        (await _api.put('$_base/appointment-items/$itemId/assignment', {
          'employee_id': employeeId,
          if (startsAt != null) 'starts_at': startsAt.toUtc().toIso8601String(),
        })).json,
      );

  Future<List<StaffMember>> staff() async => [
    for (final json in (await _api.get('$_base/staff')).body! as List<Object?>)
      StaffMember.fromJson(json! as Map<String, Object?>),
  ];

  /// Agrega al personal la cuenta con ese correo o teléfono.
  Future<StaffMember> addStaff(String user) async =>
      StaffMember.fromJson((await _api.post('$_base/staff', {'user': user.trim()})).json);

  Future<StaffMember> updateStaff(String id, EmployeeData employee) async =>
      StaffMember.fromJson((await _api.put('$_base/staff/$id', employee.toJson())).json);

  /// La saca del personal. `409` si tiene citas por atender.
  Future<void> removeStaff(String id) => _api.delete('$_base/staff/$id');

  Future<List<TimeOff>> timeOffs(String staffId) async => [
    for (final json in (await _api.get('$_base/staff/$staffId/time-offs')).body! as List<Object?>)
      TimeOff.fromJson(json! as Map<String, Object?>),
  ];

  /// Guarda el bloqueo y devuelve las citas que quedaron en conflicto.
  Future<(TimeOff, List<AppointmentItem>)> saveTimeOff(
    String staffId, {
    String? id,
    required DateTime startsAt,
    required DateTime endsAt,
    String reason = '',
  }) async {
    final body = {
      'starts_at': startsAt.toUtc().toIso8601String(),
      'ends_at': endsAt.toUtc().toIso8601String(),
      'reason': reason.trim(),
    };
    final json =
        (id == null
                ? await _api.post('$_base/staff/$staffId/time-offs', body)
                : await _api.put('$_base/time-offs/$id', body))
            .json;
    return (
      TimeOff.fromJson(json['time_off']! as Map<String, Object?>),
      [
        for (final c in json['conflicts'] as List<Object?>? ?? const [])
          AppointmentItem.fromJson(c! as Map<String, Object?>),
      ],
    );
  }

  Future<void> deleteTimeOff(String id) => _api.delete('$_base/time-offs/$id');

  Future<List<Closure>> closures() async => [
    for (final json in (await _api.get('$_base/closures')).body! as List<Object?>)
      Closure.fromJson(json! as Map<String, Object?>),
  ];

  Future<Closure> saveClosure({String? id, required DateTime date, required String name}) async {
    final body = {'date': formatIsoDate(date), 'name': name.trim()};
    return Closure.fromJson(
      (id == null ? await _api.post('$_base/closures', body) : await _api.put('$_base/closures/$id', body)).json,
    );
  }

  Future<void> deleteClosure(String id) => _api.delete('$_base/closures/$id');

  Future<BookingSettings> settings() async =>
      BookingSettings.fromJson((await _api.get('$_base/booking-settings')).json);

  Future<BookingSettings> updateSettings(BookingSettings settings) async =>
      BookingSettings.fromJson((await _api.put('$_base/booking-settings', settings.toJson())).json);
}

/// El código que regala el encargado al cancelar: para el próximo servicio.
final class CompensationGift {
  const CompensationGift({required this.kind, required this.value, this.days = 60});

  final DiscountKind kind;
  final int value;
  final int days;

  Map<String, Object?> toJson() => {'kind': kind.value, 'value': value, 'days': days};
}

/// Un cargo o descuento al cerrar un servicio, con su motivo.
final class Adjustment {
  const Adjustment({required this.discount, required this.description, required this.amount, required this.reason});

  final bool discount;
  final String description;
  final int amount;
  final String reason;

  Map<String, Object?> toJson() => {
    'kind': discount ? 'discount' : 'charge',
    'description': description.trim(),
    'amount': amount,
    'reason': reason.trim(),
  };
}
