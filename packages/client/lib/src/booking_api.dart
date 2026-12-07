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
  Future<Appointment> book(DateTime startsAt, List<BookingItem> items, {String notes = ''}) async =>
      Appointment.fromJson(
        (await _api.post('/api/appointments', {
          'starts_at': startsAt.toUtc().toIso8601String(),
          'notes': notes.trim(),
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
}
