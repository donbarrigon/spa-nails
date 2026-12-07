import 'package:shared/shared.dart';

import 'api_client.dart';

/// Reservar y "Mis citas": `/api/booking/...` (sin sesión) y
/// `/api/appointments` (con sesión).
class BookingApi {
  BookingApi(this._api);

  final ApiClient _api;

  /// El personal que el cliente puede elegir, con lo que sabe hacer.
  Future<List<Manicurist>> manicurists() async => [
    for (final json in (await _api.get('/api/booking/manicurists')).body! as List<Object?>)
      Manicurist.fromJson(json! as Map<String, Object?>),
  ];

  /// Los horarios de [day] en que encajan [items]. `422` con los errores por
  /// ítem (`items.0.service_id`).
  Future<AvailabilityDay> availability(DateTime day, List<BookingItem> items) async => AvailabilityDay.fromJson(
    (await _api.post('/api/booking/availability', {
      'date': formatIsoDate(day),
      'items': [for (final i in items) i.toJson()],
    })).json,
  );

  /// Reserva desde [startsAt] (uno de los horarios de [availability], con los
  /// mismos ítems). Queda pendiente de confirmar. `409` si el horario se ocupó.
  Future<Appointment> book(
    DateTime startsAt,
    List<BookingItem> items, {
    String notes = '',
    PaymentMethod? paymentMethod,
  }) async => Appointment.fromJson(
    (await _api.post('/api/appointments', {
      'starts_at': startsAt.toUtc().toIso8601String(),
      'notes': notes.trim(),
      'payment_method': paymentMethod?.value ?? '',
      'items': [for (final i in items) i.toJson()],
    })).json,
  );

  /// Las citas del usuario, de la más lejana a la más vieja.
  Future<List<Appointment>> appointments() async => [
    for (final json in (await _api.get('/api/appointments')).body! as List<Object?>)
      Appointment.fromJson(json! as Map<String, Object?>),
  ];

  Future<Appointment> appointment(String id) async =>
      Appointment.fromJson((await _api.get('/api/appointments/$id')).json);

  /// Cancela [itemIds] (vacío = toda la cita). Dentro del plazo es al
  /// momento; fuera queda una solicitud y [reason] es obligatorio (`422`).
  Future<Appointment> cancel(String id, {List<String> itemIds = const [], String reason = ''}) async =>
      Appointment.fromJson(
        (await _api.post('/api/appointments/$id/cancellation', {'item_ids': itemIds, 'reason': reason.trim()})).json,
      );

  /// Los horarios de [day] a los que se pueden mover [itemIds]; sus propios
  /// horarios cuentan como libres.
  Future<AvailabilityDay> rescheduleSlots(String id, DateTime day, {List<String> itemIds = const []}) async =>
      AvailabilityDay.fromJson(
        (await _api.post('/api/appointments/$id/reschedule-slots', {
          'date': formatIsoDate(day),
          'item_ids': itemIds,
        })).json,
      );

  /// Mueve [itemIds] a [startsAt] dentro del plazo (queda por confirmar), o
  /// fuera de plazo envía una solicitud con [startsAt] como preferido y
  /// [reason]. `409` si el horario se ocupó.
  Future<Appointment> reschedule(
    String id, {
    List<String> itemIds = const [],
    DateTime? startsAt,
    String reason = '',
  }) async => Appointment.fromJson(
    (await _api.post('/api/appointments/$id/reschedule', {
      'item_ids': itemIds,
      if (startsAt != null) 'starts_at': startsAt.toUtc().toIso8601String(),
      'reason': reason.trim(),
    })).json,
  );
}
