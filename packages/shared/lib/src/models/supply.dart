import 'bson.dart';
import 'product.dart';

enum InternalOrderStatus {
  requested('requested', 'Por aprobar'),
  approved('approved', 'Por entregar'),
  rejected('rejected', 'Rechazado'),
  delivered('delivered', 'Entregado');

  const InternalOrderStatus(this.value, this.label);

  final String value;
  final String label;
}

/// Lo que el spa le pide a la tienda. Al entregarlo queda como gasto, al
/// costo.
final class InternalOrder {
  const InternalOrder({
    required this.id,
    required this.requestedBy,
    required this.requesterName,
    required this.status,
    this.lines = const [],
    this.note = '',
    this.decisionNote = '',
    this.deliveredAt,
    required this.createdAt,
    this.cost,
  });

  final String id;
  final String requestedBy;
  final String requesterName;
  final InternalOrderStatus status;
  final List<InternalLine> lines;
  final String note;

  /// Lo que el encargado le dice a quien pidió.
  final String decisionNote;
  final DateTime? deliveredAt;
  final DateTime createdAt;

  /// Lo entregado menos lo devuelto; `null` si el usuario no ve costos.
  final int? cost;

  /// Todavía se puede decidir o cancelar.
  bool get pending => status != InternalOrderStatus.delivered;

  factory InternalOrder.fromJson(Map<String, Object?> json) => InternalOrder(
    id: readId(json['id']),
    requestedBy: readId(json['requested_by']),
    requesterName: json['requester_name'] as String? ?? '',
    status: InternalOrderStatus.values.firstWhere(
      (s) => s.value == json['status'],
      orElse: () => InternalOrderStatus.requested,
    ),
    lines: [
      for (final l in json['lines'] as List<Object?>? ?? const []) InternalLine.fromJson(l! as Map<String, Object?>),
    ],
    note: json['note'] as String? ?? '',
    decisionNote: json['decision_note'] as String? ?? '',
    deliveredAt: readDateOrNull(json['delivered_at']),
    createdAt: readDate(json['created_at']),
    cost: json['cost'] as int?,
  );
}

final class InternalLine {
  const InternalLine({
    required this.variantId,
    required this.description,
    required this.requested,
    this.quantity = 0,
    this.returned = 0,
    this.stockStore = 0,
  });

  final String variantId;
  final String description;
  final int requested;

  /// Lo aprobado; 0 = no se aprobó.
  final int quantity;

  /// Lo que volvió a la tienda sin abrir.
  final int returned;

  /// Lo que hay en la tienda ahora.
  final int stockStore;

  factory InternalLine.fromJson(Map<String, Object?> json) => InternalLine(
    variantId: readId(json['variant_id']),
    description: json['description'] as String? ?? '',
    requested: json['requested'] as int? ?? 0,
    quantity: json['quantity'] as int? ?? 0,
    returned: json['returned'] as int? ?? 0,
    stockStore: json['stock_store'] as int? ?? 0,
  );
}

/// Un envase que el spa empezó, con los servicios que lleva.
final class SupplyContainer {
  const SupplyContainer({
    required this.id,
    required this.variantId,
    required this.description,
    this.userId,
    this.userName = '',
    this.openedBy = '',
    required this.openedAt,
    this.finishedAt,
    this.services = 0,
    this.expectedServices = 0,
    this.lowYield = false,
  });

  final String id;
  final String variantId;
  final String description;

  /// Quién lo usa; `null` = todo el spa.
  final String? userId;
  final String userName;
  final String openedBy;
  final DateTime openedAt;

  /// `null` = sigue abierto.
  final DateTime? finishedAt;

  /// Servicios hechos mientras estuvo abierto, y los que debería rendir (0 =
  /// no se sabe).
  final int services;
  final int expectedServices;

  /// Rindió mucho menos de lo esperado; solo le llega al encargado.
  final bool lowYield;

  /// "5 de 25 servicios".
  String get yieldLabel {
    final total = expectedServices > 0 ? expectedServices : services;
    return '${expectedServices > 0 ? '$services de $total' : '$services'} ${total == 1 ? 'servicio' : 'servicios'}';
  }

  /// Cuánto rindió frente a lo esperado, en porcentaje (puede pasar de 100);
  /// `null` si no se sabe cuánto debería rendir.
  int? get yieldPercent => expectedServices > 0 ? (services * 100 / expectedServices).round() : null;

  /// Cuánto le queda al envase abierto, en porcentaje de 0 a 100, según los
  /// servicios que lleva; `null` si no se sabe cuánto debería rendir.
  int? get leftPercent => switch (yieldPercent) {
    final used? => (100 - used).clamp(0, 100),
    null => null,
  };

  /// "Lleno", "Casi lleno", "A la mitad", "Queda poco" o "Casi vacío".
  static String level(int percent) => switch (percent) {
    >= 90 => 'Lleno',
    >= 60 => 'Casi lleno',
    >= 40 => 'A la mitad',
    >= 10 => 'Queda poco',
    _ => 'Casi vacío',
  };

  /// "menos de un día", "1 día", "12 días".
  String duration(DateTime now) {
    final days = (finishedAt ?? now).difference(openedAt).inDays;
    return switch (days) {
      < 1 => 'menos de un día',
      1 => '1 día',
      _ => '$days días',
    };
  }

  factory SupplyContainer.fromJson(Map<String, Object?> json) => SupplyContainer(
    id: readId(json['id']),
    variantId: readId(json['variant_id']),
    description: json['description'] as String? ?? '',
    userId: json['user_id'] == null ? null : readId(json['user_id']),
    userName: json['user_name'] as String? ?? '',
    openedBy: json['opened_by'] == null ? '' : readId(json['opened_by']),
    openedAt: readDate(json['opened_at']),
    finishedAt: readDateOrNull(json['finished_at']),
    services: json['services'] as int? ?? 0,
    expectedServices: json['expected_services'] as int? ?? 0,
    lowYield: json['low_yield'] as bool? ?? false,
  );
}

/// Los productos de uso interno, sin costos, y el personal que los usa.
final class Supplies {
  const Supplies({this.products = const [], this.staff = const []});

  final List<Product> products;
  final List<({String id, String name})> staff;

  factory Supplies.fromJson(Map<String, Object?> json) => Supplies(
    products: [
      for (final p in json['products'] as List<Object?>? ?? const []) Product.fromJson(p! as Map<String, Object?>),
    ],
    staff: [
      for (final p in (json['staff'] as List<Object?>? ?? const []).cast<Map<String, Object?>>())
        (id: readId(p['id']), name: p['name'] as String? ?? ''),
    ],
  );
}
