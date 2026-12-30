import 'bson.dart';

/// Cómo se paga: en el local (efectivo, transferencia o tarjeta), en línea
/// (Wompi) o con el saldo a favor. Al reservar solo se elige efectivo o en
/// línea.
enum PaymentMethod {
  cash('cash', 'Efectivo'),
  online('online', 'En línea'),
  balance('balance', 'Saldo a favor'),
  transfer('transfer', 'Transferencia'),
  card('card', 'Tarjeta');

  const PaymentMethod(this.value, this.label);

  final String value;
  final String label;

  /// Transferencia y tarjeta llevan la imagen del pago, obligatoria.
  bool get needsReceipt => this == transfer || this == card;

  static PaymentMethod? tryParse(Object? value) => values.where((m) => m.value == value).firstOrNull;
}

/// Las tarifas de IVA que se le ponen a un producto o servicio.
const taxRates = [0, 5, 19];

enum AccountStatus {
  pending('pending', 'Pendiente'),
  paid('paid', 'Pagada'),
  voided('void', 'Anulada');

  const AccountStatus(this.value, this.label);

  final String value;
  final String label;

  static AccountStatus parse(Object? value) => switch (value) {
    'paid' => paid,
    'void' => voided,
    _ => pending,
  };
}

enum LineKind {
  service('service'),
  extra('extra'),
  home('home'),
  surcharge('surcharge'),
  manual('manual'),
  discount('discount'),

  /// Un producto vendido: salió del inventario de la tienda.
  product('product');

  const LineKind(this.value);

  final String value;

  static LineKind parse(Object? value) => values.firstWhere((k) => k.value == value, orElse: () => manual);
}

/// Si lo vendido en una cuenta anulada volvió a la tienda: el encargado lo
/// revisa ([pending]) y dice si volvió ([returned]) o no ([kept]).
enum ReturnStatus {
  pending('pending', 'Por revisar'),
  returned('returned', 'Volvió a la tienda'),
  kept('kept', 'No volvió');

  const ReturnStatus(this.value, this.label);

  final String value;
  final String label;

  static ReturnStatus? tryParse(Object? value) => values.where((s) => s.value == value).firstOrNull;
}

/// Una línea de la cuenta. [unitPrice] es negativo en los descuentos. Las
/// [auto] salen de la cita; las demás se agregaron a mano (con motivo) o son
/// productos vendidos.
final class AccountLine {
  const AccountLine({
    required this.id,
    required this.kind,
    required this.description,
    required this.unitPrice,
    this.quantity = 1,
    this.auto = false,
    this.itemId,
    this.variantId,
    this.stockOut = 0,
    this.returnStatus,
    this.taxRate = 0,
    this.taxAmount = 0,
    this.personName = '',
    this.reason = '',
  });

  final String id;
  final LineKind kind;
  final String description;
  final int unitPrice;
  final int quantity;
  final bool auto;
  final String? itemId;

  /// El producto vendido, en las de [LineKind.product].
  final String? variantId;

  /// Cuánto de [quantity] ya salió de la tienda: sale al quedar pagada.
  final int stockOut;

  /// En una cuenta anulada, si lo que salió volvió a la tienda.
  final ReturnStatus? returnStatus;

  /// Lo que falta por salir de la tienda en una cuenta pagada.
  int get missing => quantity - stockOut;

  /// El porcentaje de IVA congelado y el IVA incluido en la línea.
  final int taxRate;
  final int taxAmount;
  final String personName;
  final String reason;

  int get amount => unitPrice * quantity;

  bool get isProduct => kind == LineKind.product;

  factory AccountLine.fromJson(Map<String, Object?> json) => AccountLine(
    id: readId(json['id']),
    kind: LineKind.parse(json['kind']),
    description: json['description'] as String? ?? '',
    unitPrice: json['unit_price'] as int? ?? 0,
    quantity: json['quantity'] as int? ?? 1,
    auto: json['auto'] as bool? ?? false,
    itemId: json['item_id'] == null ? null : readId(json['item_id']),
    variantId: json['variant_id'] == null ? null : readId(json['variant_id']),
    stockOut: json['stock_out'] as int? ?? 0,
    returnStatus: ReturnStatus.tryParse(json['return_status']),
    taxRate: json['tax_rate'] as int? ?? 0,
    taxAmount: json['tax_amount'] as int? ?? 0,
    personName: json['person_name'] as String? ?? '',
    reason: json['reason'] as String? ?? '',
  );
}

enum PaymentStatus {
  pending('pending', 'En proceso'),
  approved('approved', 'Aprobado'),
  declined('declined', 'Rechazado');

  const PaymentStatus(this.value, this.label);

  final String value;
  final String label;

  static PaymentStatus parse(Object? value) => switch (value) {
    'pending' => pending,
    'declined' => declined,
    _ => approved,
  };
}

final class AccountPayment {
  const AccountPayment({
    required this.id,
    required this.method,
    required this.amount,
    required this.status,
    required this.createdAt,
    this.hasReceipt = false,
  });

  final String id;
  final PaymentMethod method;
  final int amount;
  final PaymentStatus status;
  final DateTime createdAt;

  /// Tiene la imagen del pago (transferencia o tarjeta).
  final bool hasReceipt;

  factory AccountPayment.fromJson(Map<String, Object?> json) => AccountPayment(
    id: readId(json['id']),
    method: PaymentMethod.tryParse(json['method']) ?? PaymentMethod.cash,
    amount: json['amount'] as int? ?? 0,
    status: PaymentStatus.parse(json['status']),
    createdAt: readDate(json['created_at']),
    hasReceipt: json['receipt'] != null,
  );
}

/// La cuenta (no factura) de una cita, a nombre del titular, o de una venta
/// en el local sin cita ([isSale]).
final class Account {
  const Account({
    required this.id,
    this.appointmentId,
    this.userId,
    required this.customerName,
    this.showNames = true,
    required this.status,
    required this.total,
    this.tax = 0,
    this.paid = 0,
    this.credited = 0,
    required this.due,
    this.appointmentStartsAt,
    required this.createdAt,
    this.paymentMethod,
    this.discountCode,
    this.onlineEnabled = false,
    this.missingStock = false,
    this.pendingReturns = 0,
    this.voidReason = '',
    this.lines = const [],
    this.payments = const [],
  });

  final String id;

  /// `null` en una venta en el local.
  final String? appointmentId;

  /// `null` si es de un cliente sin cuenta: el personal registra el pago.
  final String? userId;
  final String customerName;

  /// Agrupar las líneas por persona.
  final bool showNames;
  final AccountStatus status;
  final int total;

  /// El IVA incluido en [total].
  final int tax;

  /// Lo pagado aprobado; [credited] es lo que de eso pasó al saldo a favor.
  final int paid;
  final int credited;

  /// Lo que falta por pagar.
  final int due;

  /// Cuándo es (o fue) la cita; `null` en una venta en el local.
  final DateTime? appointmentStartsAt;
  final DateTime createdAt;

  /// Cómo dijo el cliente que pagaría al reservar.
  final PaymentMethod? paymentMethod;
  final String? discountCode;

  /// Si se puede pagar en línea (Wompi configurado y cliente registrado).
  final bool onlineEnabled;

  /// Se pagó en línea y no todo salió de la tienda porque ya no quedaba.
  final bool missingStock;

  /// Productos de la cuenta anulada que el encargado todavía no revisa.
  final int pendingReturns;
  final String voidReason;
  final List<AccountLine> lines;
  final List<AccountPayment> payments;

  bool get isPayable => status == AccountStatus.pending && due > 0;

  /// Es una venta en el local, sin cita.
  bool get isSale => appointmentId == null;

  /// "Cita del lunes 3 de marzo" o "Compra en el local del lunes 3 de marzo",
  /// con [longDay] para escribir el día.
  String origin(String Function(DateTime) longDay) => switch (appointmentStartsAt) {
    final startsAt? => 'Cita del ${longDay(startsAt)}',
    null => 'Compra en el local del ${longDay(createdAt)}',
  };

  /// Las líneas por persona (`''` = de toda la cuenta), en orden; sin
  /// [showNames], todas juntas.
  Map<String, List<AccountLine>> get groups {
    final out = <String, List<AccountLine>>{};
    for (final line in lines) {
      (out[showNames ? line.personName : ''] ??= []).add(line);
    }
    return out;
  }

  factory Account.fromJson(Map<String, Object?> json) => Account(
    id: readId(json['id']),
    appointmentId: json['appointment_id'] == null ? null : readId(json['appointment_id']),
    userId: json['user_id'] == null ? null : readId(json['user_id']),
    customerName: json['customer_name'] as String? ?? '',
    showNames: json['show_names'] as bool? ?? true,
    status: AccountStatus.parse(json['status']),
    total: json['total'] as int? ?? 0,
    tax: json['tax'] as int? ?? 0,
    paid: json['paid'] as int? ?? 0,
    credited: json['credited'] as int? ?? 0,
    due: json['due'] as int? ?? 0,
    appointmentStartsAt: readDateOrNull(json['appointment_starts_at']),
    createdAt: readDate(json['created_at']),
    paymentMethod: PaymentMethod.tryParse(json['payment_method']),
    discountCode: json['discount_code'] as String?,
    onlineEnabled: json['online_enabled'] as bool? ?? false,
    missingStock: json['missing_stock'] as bool? ?? false,
    pendingReturns: json['pending_returns'] as int? ?? 0,
    voidReason: json['void_reason'] as String? ?? '',
    lines: [
      for (final l in json['lines'] as List<Object?>? ?? const []) AccountLine.fromJson(l! as Map<String, Object?>),
    ],
    payments: [
      for (final p in json['payments'] as List<Object?>? ?? const [])
        AccountPayment.fromJson(p! as Map<String, Object?>),
    ],
  );
}

enum BalanceKind {
  credit('credit', 'Saldo a favor'),
  payment('payment', 'Pago de una cuenta'),
  refund('refund', 'Devolución');

  const BalanceKind(this.value, this.label);

  final String value;
  final String label;

  static BalanceKind parse(Object? value) => values.firstWhere((k) => k.value == value, orElse: () => credit);
}

final class BalanceMovement {
  const BalanceMovement({required this.amount, required this.kind, this.note = '', required this.createdAt});

  /// Positivo entra, negativo sale.
  final int amount;
  final BalanceKind kind;
  final String note;
  final DateTime createdAt;

  factory BalanceMovement.fromJson(Map<String, Object?> json) => BalanceMovement(
    amount: json['amount'] as int? ?? 0,
    kind: BalanceKind.parse(json['kind']),
    note: json['note'] as String? ?? '',
    createdAt: readDate(json['created_at']),
  );
}

/// El saldo a favor y sus últimos movimientos.
final class Balance {
  const Balance({required this.balance, this.movements = const []});

  final int balance;
  final List<BalanceMovement> movements;

  factory Balance.fromJson(Map<String, Object?> json) => Balance(
    balance: json['balance'] as int? ?? 0,
    movements: [
      for (final m in json['movements'] as List<Object?>? ?? const [])
        BalanceMovement.fromJson(m! as Map<String, Object?>),
    ],
  );
}

/// Cómo descuenta una promoción o un código. [price] (solo promociones)
/// deja el servicio en un precio especial.
enum DiscountKind {
  percent('percent', 'Porcentaje'),
  amount('amount', 'Monto fijo'),
  price('price', 'Precio especial');

  const DiscountKind(this.value, this.label);

  final String value;
  final String label;

  static DiscountKind parse(Object? value) => values.firstWhere((k) => k.value == value, orElse: () => percent);

  /// "20 % de descuento", "$10.000 de descuento" o "precio especial de $30.000".
  String describe(int value, String Function(int) money) => switch (this) {
    percent => '$value % de descuento',
    amount => '${money(value)} de descuento',
    price => 'precio especial de ${money(value)}',
  };
}

/// Una promoción del catálogo.
final class Promotion {
  const Promotion({
    required this.id,
    required this.title,
    this.description = '',
    this.imageUrl = '',
    this.serviceIds = const [],
    required this.kind,
    required this.value,
    required this.startsAt,
    required this.endsAt,
    this.pinnedUntil,
    this.publishedAt,
    this.active = false,
  });

  final String id;
  final String title;
  final String description;
  final String imageUrl;
  final List<String> serviceIds;
  final DiscountKind kind;
  final int value;
  final DateTime startsAt;
  final DateTime endsAt;

  /// Sus servicios van primero en el catálogo hasta esta fecha.
  final DateTime? pinnedUntil;

  /// `null` = borrador.
  final DateTime? publishedAt;

  /// Publicada y vigente ahora.
  final bool active;

  Map<String, Object?> toJson() => {
    'title': title,
    'description': description,
    'service_ids': serviceIds,
    'kind': kind.value,
    'value': value,
    'starts_at': startsAt.toUtc().toIso8601String(),
    'ends_at': endsAt.toUtc().toIso8601String(),
    'pinned_until': pinnedUntil?.toUtc().toIso8601String(),
  };

  factory Promotion.fromJson(Map<String, Object?> json) => Promotion(
    id: readId(json['id']),
    title: json['title'] as String? ?? '',
    description: json['description'] as String? ?? '',
    imageUrl: json['image_url'] as String? ?? '',
    serviceIds: [for (final id in json['service_ids'] as List<Object?>? ?? const []) readId(id)],
    kind: DiscountKind.parse(json['kind']),
    value: json['value'] as int? ?? 0,
    startsAt: readDate(json['starts_at']),
    endsAt: readDate(json['ends_at']),
    pinnedUntil: readDateOrNull(json['pinned_until']),
    publishedAt: readDateOrNull(json['published_at']),
    active: json['active'] as bool? ?? false,
  );
}

enum CodeReason {
  birthday('birthday', 'Cumpleaños'),
  compensation('compensation', 'Compensación'),
  referral('referral', 'Referido'),
  localCancellation('local_cancellation', 'Cancelación del local'),
  other('other', 'Otro');

  const CodeReason(this.value, this.label);

  final String value;
  final String label;

  static CodeReason parse(Object? value) => values.firstWhere((r) => r.value == value, orElse: () => other);
}

/// A qué servicios o productos aplica un código: a todos, a los elegidos o
/// a ninguno.
enum CodeScope {
  all('all', 'Todos'),
  some('some', 'Algunos'),
  none('none', 'Ninguno');

  const CodeScope(this.value, this.label);

  final String value;
  final String label;

  static CodeScope? tryParse(Object? value) => values.where((s) => s.value == value).firstOrNull;
}

/// Un código de descuento. Aplica a los servicios que diga [serviceScope] y a
/// los productos que diga [productScope]; las listas solo cuentan con
/// [CodeScope.some].
final class DiscountCode {
  const DiscountCode({
    this.id = '',
    required this.code,
    required this.kind,
    required this.value,
    this.serviceScope = CodeScope.all,
    this.serviceIds = const [],
    this.productScope = CodeScope.none,
    this.productIds = const [],
    this.startsAt,
    this.endsAt,
    this.maxUses,
    this.maxUsesPerUser,
    this.userId,
    this.reason = CodeReason.other,
    this.note = '',
    this.uses = 0,
  });

  final String id;
  final String code;

  /// Solo [DiscountKind.percent] o [DiscountKind.amount].
  final DiscountKind kind;
  final int value;
  final CodeScope serviceScope;
  final List<String> serviceIds;
  final CodeScope productScope;

  /// Productos del catálogo (no variantes).
  final List<String> productIds;
  final DateTime? startsAt;
  final DateTime? endsAt;
  final int? maxUses;
  final int? maxUsesPerUser;

  /// El único cliente que puede usarlo, si se asignó.
  final String? userId;
  final CodeReason reason;
  final String note;
  final int uses;

  Map<String, Object?> toJson() => {
    'code': code,
    'kind': kind.value,
    'value': value,
    'service_scope': serviceScope.value,
    'service_ids': serviceScope == CodeScope.some ? serviceIds : const <String>[],
    'product_scope': productScope.value,
    'product_ids': productScope == CodeScope.some ? productIds : const <String>[],
    'starts_at': startsAt?.toUtc().toIso8601String(),
    'ends_at': endsAt?.toUtc().toIso8601String(),
    'max_uses': maxUses,
    'max_uses_per_user': maxUsesPerUser,
    'user_id': userId,
    'reason': reason.value,
    'note': note,
  };

  factory DiscountCode.fromJson(Map<String, Object?> json) => DiscountCode(
    id: readId(json['id']),
    code: json['code'] as String? ?? '',
    kind: DiscountKind.parse(json['kind']),
    value: json['value'] as int? ?? 0,
    serviceScope: CodeScope.tryParse(json['service_scope']) ?? CodeScope.all,
    serviceIds: [for (final id in json['service_ids'] as List<Object?>? ?? const []) readId(id)],
    productScope: CodeScope.tryParse(json['product_scope']) ?? CodeScope.none,
    productIds: [for (final id in json['product_ids'] as List<Object?>? ?? const []) readId(id)],
    startsAt: readDateOrNull(json['starts_at']),
    endsAt: readDateOrNull(json['ends_at']),
    maxUses: json['max_uses'] as int?,
    maxUsesPerUser: json['max_uses_per_user'] as int?,
    userId: json['user_id'] == null ? null : readId(json['user_id']),
    reason: CodeReason.parse(json['reason']),
    note: json['note'] as String? ?? '',
    uses: json['uses'] as int? ?? 0,
  );
}
