import 'bson.dart';
import 'billing.dart';

/// Hora del local: Colombia, UTC−5 sin horario de verano. Las horas de la
/// API vienen en UTC; se muestran siempre en la hora del local, no en la
/// del dispositivo.
const localOffset = Duration(hours: -5);

/// [utc] en la hora del local, como un `DateTime` "de pared" (UTC con los
/// números del local): leer `.hour`, `.day`... directo.
DateTime toLocal(DateTime utc) => utc.toUtc().add(localOffset);

/// La hora de pared del local [wall] (ej. lunes 9:00) en UTC, para la API.
DateTime fromLocal(DateTime wall) =>
    DateTime.utc(wall.year, wall.month, wall.day, wall.hour, wall.minute).subtract(localOffset);

/// `2027-01-04`, la fecha que piden la agenda y los cierres.
String formatIsoDate(DateTime day) =>
    '${day.year.toString().padLeft(4, '0')}-${day.month.toString().padLeft(2, '0')}-${day.day.toString().padLeft(2, '0')}';

const _weekdays = ['lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado', 'domingo'];
const _months = [
  'enero',
  'febrero',
  'marzo',
  'abril',
  'mayo',
  'junio',
  'julio',
  'agosto',
  'septiembre',
  'octubre',
  'noviembre',
  'diciembre',
];

/// `9:30 a. m.` de una hora de la API, en la hora del local.
String formatClock(DateTime utc) {
  final local = toLocal(utc);
  final hour = local.hour % 12 == 0 ? 12 : local.hour % 12;
  return '$hour:${local.minute.toString().padLeft(2, '0')} ${local.hour < 12 ? 'a. m.' : 'p. m.'}';
}

/// `Lunes 4 de enero` de un día (sin hora) o de una hora de la API.
String formatLongDay(DateTime day, {bool utc = true}) {
  final local = utc ? toLocal(day) : day;
  final text = '${_weekdays[local.weekday - 1]} ${local.day} de ${_months[local.month - 1]}';
  return text[0].toUpperCase() + text.substring(1);
}

/// Estado de un ítem de la cita (y el resumen de la cita).
enum AppointmentStatus {
  pending('pending', 'Pendiente de confirmar'),
  confirmed('confirmed', 'Confirmada'),
  rejected('rejected', 'Rechazada'),
  inProgress('in_progress', 'En atención'),
  completed('completed', 'Completada'),
  cancelled('cancelled', 'Cancelada'),
  noShow('no_show', 'No asistió');

  const AppointmentStatus(this.value, this.label);

  final String value;
  final String label;

  static AppointmentStatus parse(Object? value) =>
      values.firstWhere((s) => s.value == value, orElse: () => AppointmentStatus.pending);

  /// A qué estados la puede pasar la manicurista (o el encargado). Cancelar y
  /// reasignar van aparte.
  List<AppointmentStatus> get next => switch (this) {
    pending => const [confirmed, rejected],
    confirmed => const [inProgress, noShow],
    inProgress => const [completed],
    _ => const [],
  };

  /// Si todavía se puede mover a otra manicurista u hora.
  bool get movable => this == pending || this == confirmed || this == rejected;

  /// Qué dice el botón que pasa a este estado.
  String get action => switch (this) {
    confirmed => 'Confirmar',
    rejected => 'Rechazar',
    inProgress => 'Empezar',
    completed => 'Terminar',
    noShow => 'No asistió',
    _ => label,
  };
}

/// Un extra marcado en un ítem: copia del precio y la duración al reservar.
final class ItemExtra {
  const ItemExtra({required this.extraId, required this.name, required this.price, required this.durationMin});

  final String extraId;
  final String name;
  final int price;
  final int durationMin;

  factory ItemExtra.fromJson(Map<String, Object?> json) => ItemExtra(
    extraId: readId(json['extra_id']),
    name: json['name'] as String? ?? '',
    price: json['price'] as int? ?? 0,
    durationMin: json['duration_min'] as int? ?? 0,
  );
}

/// Lo que se le hace a una persona de la cita.
final class AppointmentItem {
  const AppointmentItem({
    required this.id,
    required this.personName,
    required this.serviceId,
    required this.serviceName,
    required this.servicePrice,
    required this.serviceDurationMin,
    this.extras = const [],
    required this.employeeId,
    required this.employeeName,
    required this.startsAt,
    required this.endsAt,
    required this.status,
    this.statusReason,
    this.promotionName = '',
    this.promotionDiscount = 0,
    this.requestedServiceName,
  });

  final String id;
  final String personName;
  final String serviceId;
  final String serviceName;
  final int servicePrice;
  final int serviceDurationMin;
  final List<ItemExtra> extras;
  final String employeeId;
  final String employeeName;
  final DateTime startsAt;
  final DateTime endsAt;
  final AppointmentStatus status;

  /// El motivo del rechazo.
  final String? statusReason;

  /// La promoción del servicio al reservar y lo que descuenta.
  final String promotionName;
  final int promotionDiscount;

  /// El servicio que se pidió, si al cerrar se cobró otro.
  final String? requestedServiceName;

  /// El servicio más sus extras, sin la promoción.
  int get price => servicePrice + extras.fold(0, (sum, e) => sum + e.price);

  factory AppointmentItem.fromJson(Map<String, Object?> json) => AppointmentItem(
    id: readId(json['id']),
    personName: json['person_name'] as String? ?? '',
    serviceId: readId(json['service_id']),
    serviceName: json['service_name'] as String? ?? '',
    servicePrice: json['service_price'] as int? ?? 0,
    serviceDurationMin: json['service_duration_min'] as int? ?? 0,
    extras: [
      for (final e in json['extras'] as List<Object?>? ?? const []) ItemExtra.fromJson(e! as Map<String, Object?>),
    ],
    employeeId: readId(json['employee_id']),
    employeeName: json['employee_name'] as String? ?? '',
    startsAt: readDate(json['starts_at']),
    endsAt: readDate(json['ends_at']),
    status: AppointmentStatus.parse(json['status']),
    statusReason: json['status_reason'] as String?,
    promotionName: json['promotion_name'] as String? ?? '',
    promotionDiscount: json['promotion_discount'] as int? ?? 0,
    requestedServiceName: (json['requested'] as Map<String, Object?>?)?['service_name'] as String?,
  );
}

/// Una cita: el titular y sus ítems.
final class Appointment {
  const Appointment({
    required this.id,
    this.userId,
    required this.customerName,
    this.customerPhone,
    this.fromStaff = false,
    this.notes = '',
    required this.startsAt,
    required this.endsAt,
    required this.createdAt,
    required this.items,
    required this.total,
    required this.status,
    this.confirmBy,
    this.changeUntil,
    this.requests = const [],
    this.paymentMethod,
    this.accountId,
    this.pendingAccounts = 0,
  });

  /// Cómo dijo el cliente que pagaría; `null` si no eligió.
  final PaymentMethod? paymentMethod;

  /// La cuenta de la cita, si ya se generó.
  final String? accountId;

  /// Las otras cuentas por pagar del titular (advertencia para el personal).
  final int pendingAccounts;

  final String id;

  /// `null` si es un cliente sin cuenta que agendó el personal.
  final String? userId;
  final String customerName;
  final String? customerPhone;
  final bool fromStaff;
  final String notes;
  final DateTime startsAt;
  final DateTime endsAt;
  final DateTime createdAt;
  final List<AppointmentItem> items;
  final int total;
  final AppointmentStatus status;

  /// Hasta cuándo hay para confirmar; `null` si nada está pendiente.
  final DateTime? confirmBy;

  /// Pasó el plazo y alguien no ha confirmado: el encargado debe actuar.
  bool isOverdue(DateTime now) => confirmBy != null && now.isAfter(confirmBy!);

  /// Hasta cuándo el cliente cancela o reprograma solo; después envía una
  /// solicitud. `null` si ya no queda nada por cambiar.
  final DateTime? changeUntil;

  /// Las solicitudes de cancelar o reprogramar fuera de plazo, la más nueva primero.
  final List<AppointmentRequest> requests;

  /// Los ítems que todavía se pueden cancelar o mover.
  List<AppointmentItem> get changeableItems => [
    for (final item in items)
      if (item.status == AppointmentStatus.pending || item.status == AppointmentStatus.confirmed) item,
  ];

  /// Si cambiar ahora es al momento (dentro del plazo) o una solicitud.
  bool canChangeNow(DateTime now) => changeUntil != null && !now.isAfter(changeUntil!);

  /// Las solicitudes sin decidir.
  List<AppointmentRequest> get pendingRequests => [
    for (final r in requests)
      if (r.status == RequestStatus.pending) r,
  ];

  factory Appointment.fromJson(Map<String, Object?> json) => Appointment(
    id: readId(json['id']),
    userId: json['user_id'] == null ? null : readId(json['user_id']),
    customerName: json['customer_name'] as String? ?? '',
    customerPhone: json['customer_phone'] as String?,
    fromStaff: json['source'] == 'staff',
    notes: json['notes'] as String? ?? '',
    startsAt: readDate(json['starts_at']),
    endsAt: readDate(json['ends_at']),
    createdAt: readDate(json['created_at']),
    items: [
      for (final i in json['items'] as List<Object?>? ?? const []) AppointmentItem.fromJson(i! as Map<String, Object?>),
    ],
    total: json['total'] as int? ?? 0,
    status: AppointmentStatus.parse(json['status']),
    confirmBy: readDateOrNull(json['confirm_by']),
    changeUntil: readDateOrNull(json['change_until']),
    requests: [
      for (final r in json['requests'] as List<Object?>? ?? const [])
        AppointmentRequest.fromJson(r! as Map<String, Object?>),
    ],
    paymentMethod: PaymentMethod.tryParse(json['payment_method']),
    accountId: json['account_id'] == null ? null : readId(json['account_id']),
    pendingAccounts: json['pending_accounts'] as int? ?? 0,
  );
}

enum RequestKind {
  cancel('cancel', 'Cancelar'),
  reschedule('reschedule', 'Reprogramar');

  const RequestKind(this.value, this.label);

  final String value;
  final String label;

  static RequestKind parse(Object? value) => value == 'reschedule' ? reschedule : cancel;
}

enum RequestStatus {
  pending('pending', 'Pendiente'),
  approved('approved', 'Aprobada'),
  rejected('rejected', 'Rechazada');

  const RequestStatus(this.value, this.label);

  final String value;
  final String label;

  static RequestStatus parse(Object? value) => values.firstWhere((s) => s.value == value, orElse: () => pending);
}

/// Una solicitud de cancelar o reprogramar fuera de plazo. Mientras está
/// pendiente la cita sigue en pie.
final class AppointmentRequest {
  const AppointmentRequest({
    required this.id,
    required this.kind,
    required this.itemIds,
    this.reason = '',
    this.preferredStartsAt,
    this.status = RequestStatus.pending,
    this.decisionNote = '',
    this.surcharge = 0,
    this.suggestedSurcharge = 0,
    required this.createdAt,
  });

  final String id;
  final RequestKind kind;
  final List<String> itemIds;
  final String reason;

  /// El horario que pide al reprogramar.
  final DateTime? preferredStartsAt;
  final RequestStatus status;
  final String decisionNote;

  /// El recargo que se decidió por cancelar tarde, en pesos.
  final int surcharge;

  /// El recargo que sugiere la configuración para lo que pide cancelar.
  final int suggestedSurcharge;
  final DateTime createdAt;

  factory AppointmentRequest.fromJson(Map<String, Object?> json) => AppointmentRequest(
    id: readId(json['id']),
    kind: RequestKind.parse(json['kind']),
    itemIds: [for (final id in json['item_ids'] as List<Object?>? ?? const []) readId(id)],
    reason: json['reason'] as String? ?? '',
    preferredStartsAt: readDateOrNull(json['preferred_starts_at']),
    status: RequestStatus.parse(json['status']),
    decisionNote: json['decision_note'] as String? ?? '',
    surcharge: json['surcharge'] as int? ?? 0,
    suggestedSurcharge: json['suggested_surcharge'] as int? ?? 0,
    createdAt: readDate(json['created_at']),
  );
}

/// Una manicurista que el cliente puede elegir, con lo que sabe hacer.
final class Manicurist {
  const Manicurist({
    required this.id,
    required this.name,
    this.avatar = '',
    this.serviceIds = const [],
    this.extraIds = const [],
  });

  final String id;
  final String name;
  final String avatar;
  final List<String> serviceIds;
  final List<String> extraIds;

  /// Si hace el servicio con todos esos extras.
  bool canDo(String serviceId, Iterable<String> extras) =>
      serviceIds.contains(serviceId) && extras.every(extraIds.contains);

  factory Manicurist.fromJson(Map<String, Object?> json) => Manicurist(
    id: readId(json['id']),
    name: json['name'] as String? ?? '',
    avatar: json['avatar'] as String? ?? '',
    serviceIds: _ids(json['service_ids']),
    extraIds: _ids(json['extra_ids']),
  );
}

/// Un ítem por reservar: para quién, qué servicio, qué extras y, si se
/// eligió, qué manicurista.
final class BookingItem {
  const BookingItem({required this.personName, required this.serviceId, this.extraIds = const [], this.employeeId});

  final String personName;
  final String serviceId;
  final List<String> extraIds;
  final String? employeeId;

  Map<String, Object?> toJson() => {
    'person_name': personName.trim(),
    'service_id': serviceId,
    'extra_ids': extraIds,
    'employee_id': employeeId,
  };
}

/// Dónde queda cada ítem en un horario, en el orden pedido.
final class SlotPlacement {
  const SlotPlacement({
    required this.employeeId,
    required this.employeeName,
    required this.startsAt,
    required this.endsAt,
  });

  final String employeeId;
  final String employeeName;
  final DateTime startsAt;
  final DateTime endsAt;

  factory SlotPlacement.fromJson(Map<String, Object?> json) => SlotPlacement(
    employeeId: readId(json['employee_id']),
    employeeName: json['employee_name'] as String? ?? '',
    startsAt: readDate(json['starts_at']),
    endsAt: readDate(json['ends_at']),
  );
}

/// Un horario en que encaja todo lo pedido.
final class Slot {
  const Slot({required this.startsAt, required this.endsAt, required this.items});

  final DateTime startsAt;
  final DateTime endsAt;
  final List<SlotPlacement> items;

  factory Slot.fromJson(Map<String, Object?> json) => Slot(
    startsAt: readDate(json['starts_at']),
    endsAt: readDate(json['ends_at']),
    items: [
      for (final i in json['items'] as List<Object?>? ?? const []) SlotPlacement.fromJson(i! as Map<String, Object?>),
    ],
  );
}

/// Los horarios de un día. [closed]: el local cierra ([closure] dice por qué).
final class AvailabilityDay {
  const AvailabilityDay({required this.date, this.closed = false, this.closure, this.slots = const []});

  final String date;
  final bool closed;
  final String? closure;
  final List<Slot> slots;

  factory AvailabilityDay.fromJson(Map<String, Object?> json) => AvailabilityDay(
    date: json['date'] as String? ?? '',
    closed: json['closed'] as bool? ?? false,
    closure: json['closure'] as String?,
    slots: [for (final s in json['slots'] as List<Object?>? ?? const []) Slot.fromJson(s! as Map<String, Object?>)],
  );
}

List<String> _ids(Object? value) => [for (final id in value as List<Object?>? ?? const []) readId(id)];
