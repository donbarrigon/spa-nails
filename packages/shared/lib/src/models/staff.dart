import 'bson.dart';

/// Día del horario semanal; [value] es como lo guarda el backend.
enum Weekday {
  monday('Lunes'),
  tuesday('Martes'),
  wednesday('Miércoles'),
  thursday('Jueves'),
  friday('Viernes'),
  saturday('Sábado'),
  sunday('Domingo');

  const Weekday(this.label);

  final String label;

  String get value => name;

  static Weekday? tryParse(Object? value) => values.where((d) => d.name == value).firstOrNull;
}

/// Un turno: `HH:MM` a `HH:MM` (24 h).
final class TimeRange {
  const TimeRange({required this.start, required this.end});

  final String start;
  final String end;

  factory TimeRange.fromJson(Map<String, Object?> json) =>
      TimeRange(start: json['start'] as String? ?? '', end: json['end'] as String? ?? '');

  Map<String, Object?> toJson() => {'start': start, 'end': end};
}

/// Los turnos de un día; varios = turno partido.
final class DaySchedule {
  const DaySchedule({required this.day, this.ranges = const []});

  final Weekday day;
  final List<TimeRange> ranges;

  factory DaySchedule.fromJson(Map<String, Object?> json) => DaySchedule(
    day: Weekday.tryParse(json['day']) ?? Weekday.monday,
    ranges: [
      for (final r in json['ranges'] as List<Object?>? ?? const []) TimeRange.fromJson(r! as Map<String, Object?>),
    ],
  );

  Map<String, Object?> toJson() => {
    'day': day.value,
    'ranges': [for (final r in ranges) r.toJson()],
  };
}

/// Lo que sabe hacer un empleado.
final class Skills {
  const Skills({this.serviceIds = const [], this.extraIds = const [], this.homeService = false});

  final List<String> serviceIds;
  final List<String> extraIds;
  final bool homeService;

  factory Skills.fromJson(Map<String, Object?> json) => Skills(
    serviceIds: _ids(json['service_ids']),
    extraIds: _ids(json['extra_ids']),
    homeService: json['home_service'] as bool? ?? false,
  );

  Map<String, Object?> toJson() => {'service_ids': serviceIds, 'extra_ids': extraIds, 'home_service': homeService};
}

/// Datos laborales de un empleado.
final class EmployeeData {
  const EmployeeData({this.eps = '', this.pension = '', this.schedule = const [], this.skills = const Skills()});

  final String eps;
  final String pension;
  final List<DaySchedule> schedule;
  final Skills skills;

  /// Los turnos de [day]; vacío si no trabaja.
  List<TimeRange> rangesOf(Weekday day) => schedule.where((d) => d.day == day).firstOrNull?.ranges ?? const [];

  factory EmployeeData.fromJson(Map<String, Object?> json) => EmployeeData(
    eps: json['eps'] as String? ?? '',
    pension: json['pension'] as String? ?? '',
    schedule: [
      for (final d in json['schedule'] as List<Object?>? ?? const []) DaySchedule.fromJson(d! as Map<String, Object?>),
    ],
    skills: Skills.fromJson(json['skills'] as Map<String, Object?>? ?? const {}),
  );

  Map<String, Object?> toJson() => {
    'eps': eps,
    'pension': pension,
    'schedule': [for (final d in schedule) d.toJson()],
    'skills': skills.toJson(),
  };
}

/// Un empleado como lo ve el dashboard.
final class StaffMember {
  const StaffMember({
    required this.id,
    required this.name,
    this.nickname = '',
    this.email = '',
    this.phone = '',
    this.avatar = '',
    this.roles = const [],
    this.employee = const EmployeeData(),
  });

  final String id;
  final String name;
  final String nickname;
  final String email;
  final String phone;
  final String avatar;
  final List<String> roles;
  final EmployeeData employee;

  factory StaffMember.fromJson(Map<String, Object?> json) => StaffMember(
    id: readId(json['id']),
    name: json['name'] as String? ?? '',
    nickname: json['nickname'] as String? ?? '',
    email: json['email'] as String? ?? '',
    phone: json['phone'] as String? ?? '',
    avatar: json['avatar'] as String? ?? '',
    roles: (json['roles'] as List<Object?>? ?? const []).cast<String>(),
    employee: EmployeeData.fromJson(json['employee'] as Map<String, Object?>? ?? const {}),
  );
}

/// Un bloqueo (fuera de servicio) de un empleado.
final class TimeOff {
  const TimeOff({
    required this.id,
    required this.userId,
    required this.startsAt,
    required this.endsAt,
    this.reason = '',
  });

  final String id;
  final String userId;
  final DateTime startsAt;
  final DateTime endsAt;
  final String reason;

  factory TimeOff.fromJson(Map<String, Object?> json) => TimeOff(
    id: readId(json['id']),
    userId: readId(json['user_id']),
    startsAt: readDate(json['starts_at']),
    endsAt: readDate(json['ends_at']),
    reason: json['reason'] as String? ?? '',
  );
}

/// Un día en que el local cierra.
final class Closure {
  const Closure({required this.id, required this.date, required this.name});

  final String id;

  /// `2027-01-04`.
  final String date;
  final String name;

  factory Closure.fromJson(Map<String, Object?> json) =>
      Closure(id: readId(json['id']), date: json['date'] as String? ?? '', name: json['name'] as String? ?? '');
}

/// La configuración de la agenda.
final class BookingSettings {
  const BookingSettings({
    this.confirmationMinutes = 120,
    this.slotMinutes = 15,
    this.minNoticeMinutes = 60,
    this.daysAhead = 60,
    this.contactPhone = '',
    this.contactWhatsApp = '',
    this.changeHours = 24,
    this.toleranceMinutes = 15,
    this.surchargeKind = SurchargeKind.percent,
    this.surchargeValue = 0,
    this.reminderMinutes = 60,
    this.taxEnabled = false,
  });

  /// Plazo para confirmar una cita que pidió el cliente.
  final int confirmationMinutes;

  /// Cada cuánto empieza un horario.
  final int slotMinutes;

  /// Anticipación mínima con que reserva el cliente.
  final int minNoticeMinutes;

  /// Hasta cuántos días adelante reserva el cliente.
  final int daysAhead;

  /// Números del spa para los botones de llamar y WhatsApp del cliente;
  /// vacío = sin botón.
  final String contactPhone;
  final String contactWhatsApp;

  /// Con al menos estas horas de anticipación el cliente cancela o
  /// reprograma solo; con menos, envía una solicitud.
  final int changeHours;

  /// Cuánto se espera a que llegue la persona antes de avisar al encargado.
  final int toleranceMinutes;

  /// El recargo sugerido por cancelar tarde: pesos o porcentaje de lo cancelado.
  final SurchargeKind surchargeKind;
  final int surchargeValue;

  /// Cuánto antes de la cita se le recuerda al cliente; 0 = sin recordatorio.
  final int reminderMinutes;

  /// Cobra el IVA de cada producto y servicio. Lo que ya estaba en una cuenta
  /// conserva el suyo.
  final bool taxEnabled;

  static const slotChoices = [5, 10, 15, 20, 30, 60];

  factory BookingSettings.fromJson(Map<String, Object?> json) => BookingSettings(
    confirmationMinutes: json['confirmation_minutes'] as int? ?? 120,
    slotMinutes: json['slot_minutes'] as int? ?? 15,
    minNoticeMinutes: json['min_notice_minutes'] as int? ?? 60,
    daysAhead: json['days_ahead'] as int? ?? 60,
    contactPhone: json['contact_phone'] as String? ?? '',
    contactWhatsApp: json['contact_whatsapp'] as String? ?? '',
    changeHours: json['change_hours'] as int? ?? 24,
    toleranceMinutes: json['tolerance_minutes'] as int? ?? 15,
    surchargeKind: json['surcharge_kind'] == 'amount' ? SurchargeKind.amount : SurchargeKind.percent,
    surchargeValue: json['surcharge_value'] as int? ?? 0,
    reminderMinutes: json['reminder_minutes'] as int? ?? 60,
    taxEnabled: json['tax_enabled'] as bool? ?? false,
  );

  Map<String, Object?> toJson() => {
    'confirmation_minutes': confirmationMinutes,
    'slot_minutes': slotMinutes,
    'min_notice_minutes': minNoticeMinutes,
    'days_ahead': daysAhead,
    'contact_phone': contactPhone,
    'contact_whatsapp': contactWhatsApp,
    'change_hours': changeHours,
    'tolerance_minutes': toleranceMinutes,
    'surcharge_kind': surchargeKind.value,
    'surcharge_value': surchargeValue,
    'reminder_minutes': reminderMinutes,
    'tax_enabled': taxEnabled,
  };
}

enum SurchargeKind {
  amount('amount', 'Monto fijo'),
  percent('percent', 'Porcentaje');

  const SurchargeKind(this.value, this.label);

  final String value;
  final String label;
}

/// Un cliente registrado, para agendarle desde el dashboard.
final class Customer {
  const Customer({required this.id, required this.name, this.email = '', this.phone = ''});

  final String id;
  final String name;
  final String email;
  final String phone;

  factory Customer.fromJson(Map<String, Object?> json) => Customer(
    id: readId(json['id']),
    name: json['name'] as String? ?? '',
    email: json['email'] as String? ?? '',
    phone: json['phone'] as String? ?? '',
  );
}

List<String> _ids(Object? value) => [for (final id in value as List<Object?>? ?? const []) readId(id)];
