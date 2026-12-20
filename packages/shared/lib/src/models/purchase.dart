import 'bson.dart';
import 'product.dart';

final class Supplier {
  const Supplier({this.id = '', required this.name, this.taxId = '', this.phone = '', this.email = '', this.note = ''});

  final String id;
  final String name;

  /// NIT o cédula.
  final String taxId;
  final String phone;
  final String email;
  final String note;

  Map<String, Object?> toJson() => {'name': name, 'tax_id': taxId, 'phone': phone, 'email': email, 'note': note};

  factory Supplier.fromJson(Map<String, Object?> json) => Supplier(
    id: readId(json['id']),
    name: json['name'] as String? ?? '',
    taxId: json['tax_id'] as String? ?? '',
    phone: json['phone'] as String? ?? '',
    email: json['email'] as String? ?? '',
    note: json['note'] as String? ?? '',
  );
}

/// Lo que se le pide a un proveedor; puede llegar en varias compras.
final class PurchaseOrder {
  const PurchaseOrder({
    this.id = '',
    required this.supplierId,
    this.supplierName = '',
    this.lines = const [],
    this.note = '',
    this.closedAt,
    this.complete = false,
    this.createdAt,
  });

  final String id;
  final String supplierId;
  final String supplierName;
  final List<OrderLine> lines;
  final String note;

  /// Cuándo se dejó de esperar lo que falta.
  final DateTime? closedAt;

  /// Ya llegó todo lo pedido.
  final bool complete;
  final DateTime? createdAt;

  /// Todavía se espera algo.
  bool get pending => closedAt == null && !complete;

  Map<String, Object?> toJson() => {
    'supplier_id': supplierId,
    'note': note,
    'lines': [
      for (final line in lines) {'variant_id': line.variantId, 'quantity': line.quantity},
    ],
  };

  factory PurchaseOrder.fromJson(Map<String, Object?> json) => PurchaseOrder(
    id: readId(json['id']),
    supplierId: readId(json['supplier_id']),
    supplierName: json['supplier_name'] as String? ?? '',
    lines: [
      for (final l in json['lines'] as List<Object?>? ?? const []) OrderLine.fromJson(l! as Map<String, Object?>),
    ],
    note: json['note'] as String? ?? '',
    closedAt: readDateOrNull(json['closed_at']),
    complete: json['complete'] as bool? ?? false,
    createdAt: readDateOrNull(json['created_at']),
  );
}

final class OrderLine {
  const OrderLine({required this.variantId, required this.description, required this.quantity, this.received = 0});

  final String variantId;
  final String description;
  final int quantity;
  final int received;

  int get missing => quantity > received ? quantity - received : 0;

  factory OrderLine.fromJson(Map<String, Object?> json) => OrderLine(
    variantId: readId(json['variant_id']),
    description: json['description'] as String? ?? '',
    quantity: json['quantity'] as int? ?? 0,
    received: json['received'] as int? ?? 0,
  );
}

/// El ingreso de una factura de compra. Sus existencias entran al cerrarla.
final class Purchase {
  const Purchase({
    this.id = '',
    required this.supplierId,
    this.supplierName = '',
    this.purchaseOrderId,
    required this.invoiceNumber,
    this.invoiceDate,
    this.invoiceTotal,
    this.fileUrl = '',
    this.fileName = '',
    this.note = '',
    this.open = true,
    this.holderId = '',
    this.holderName = '',
    this.receivedAt,
    this.lines = const [],
    this.total = 0,
  });

  final String id;
  final String supplierId;
  final String supplierName;
  final String? purchaseOrderId;
  final String invoiceNumber;

  /// `2026-12-20`.
  final String? invoiceDate;
  final int? invoiceTotal;

  /// La foto o el PDF de la factura; se descarga con la sesión.
  final String fileUrl;
  final String fileName;
  final String note;
  final bool open;

  /// Quién lo está ingresando.
  final String holderId;
  final String holderName;

  /// La primera vez que entró al inventario.
  final DateTime? receivedAt;
  final List<PurchaseLine> lines;

  /// La suma de las líneas.
  final int total;

  /// Lo que conviene revisar antes de terminar: la suma no da el total de la
  /// factura, o un costo cambió mucho frente a la compra anterior.
  List<String> warnings(String Function(int) money) => [
    if (invoiceTotal case final expected? when expected != total)
      'Los productos suman ${money(total)} y la factura dice ${money(expected)}.',
    for (final line in lines)
      if (line.costJumped) '${line.description}: antes costó ${money(line.lastCost)} y ahora ${money(line.unitCost)}.',
  ];

  Map<String, Object?> toJson() => {
    'supplier_id': supplierId,
    'purchase_order_id': purchaseOrderId,
    'invoice_number': invoiceNumber,
    'invoice_date': invoiceDate,
    'invoice_total': invoiceTotal,
    'note': note,
  };

  factory Purchase.fromJson(Map<String, Object?> json) => Purchase(
    id: readId(json['id']),
    supplierId: readId(json['supplier_id']),
    supplierName: json['supplier_name'] as String? ?? '',
    purchaseOrderId: json['purchase_order_id'] == null ? null : readId(json['purchase_order_id']),
    invoiceNumber: json['invoice_number'] as String? ?? '',
    invoiceDate: json['invoice_date'] as String?,
    invoiceTotal: json['invoice_total'] as int?,
    fileUrl: json['file_url'] as String? ?? '',
    fileName: (json['file'] as Map<String, Object?>?)?['name'] as String? ?? '',
    note: json['note'] as String? ?? '',
    open: json['status'] == 'open',
    holderId: readId(json['holder_id']),
    holderName: json['holder_name'] as String? ?? '',
    receivedAt: readDateOrNull(json['received_at']),
    lines: [
      for (final l in json['lines'] as List<Object?>? ?? const []) PurchaseLine.fromJson(l! as Map<String, Object?>),
    ],
    total: json['total'] as int? ?? 0,
  );
}

final class PurchaseLine {
  const PurchaseLine({
    required this.id,
    required this.variantId,
    required this.description,
    required this.quantity,
    required this.unitCost,
    this.lastCost = 0,
  });

  final String id;
  final String variantId;
  final String description;

  /// 0 = ya había entrado y sale al terminar.
  final int quantity;
  final int unitCost;

  /// A cómo se compró la última vez; 0 = nunca.
  final int lastCost;

  /// El costo cambió 20 % o más frente a la última compra.
  bool get costJumped => quantity > 0 && lastCost > 0 && (unitCost - lastCost).abs() * 5 >= lastCost;

  factory PurchaseLine.fromJson(Map<String, Object?> json) => PurchaseLine(
    id: readId(json['id']),
    variantId: readId(json['variant_id']),
    description: json['description'] as String? ?? '',
    quantity: json['quantity'] as int? ?? 0,
    unitCost: json['unit_cost'] as int? ?? 0,
    lastCost: json['last_cost'] as int? ?? 0,
  );
}

enum StockLocation {
  store('store', 'Tienda'),
  spa('spa', 'Spa');

  const StockLocation(this.value, this.label);

  final String value;
  final String label;
}

enum StockKind {
  purchase('purchase', 'Compra'),
  count('count', 'Conteo'),
  damage('damage', 'Daño'),
  loss('loss', 'Pérdida'),
  internalOrder('internal_order', 'Pedido interno'),
  internalReturn('internal_return', 'Devolución interna'),
  finished('finished', 'Envase terminado');

  const StockKind(this.value, this.label);

  final String value;
  final String label;

  /// Las que se hacen a mano.
  static const manual = [count, damage, loss];
}

/// Un cambio de las existencias: positivo entra, negativo sale.
final class StockMovement {
  const StockMovement({
    required this.location,
    required this.kind,
    required this.quantity,
    required this.balance,
    this.reason = '',
    this.createdByName = '',
    required this.createdAt,
  });

  final StockLocation location;
  final StockKind kind;
  final int quantity;
  final int balance;
  final String reason;
  final String createdByName;
  final DateTime createdAt;

  factory StockMovement.fromJson(Map<String, Object?> json) => StockMovement(
    location: json['location'] == 'spa' ? StockLocation.spa : StockLocation.store,
    kind: StockKind.values.firstWhere((k) => k.value == json['kind'], orElse: () => StockKind.count),
    quantity: json['quantity'] as int? ?? 0,
    balance: json['balance'] as int? ?? 0,
    reason: json['reason'] as String? ?? '',
    createdByName: json['created_by_name'] as String? ?? '',
    createdAt: readDate(json['created_at']),
  );
}

/// Una variante con su producto: lo que se escanea, se cuenta y se compra.
final class StockItem {
  const StockItem(this.product, this.variant);

  final Product product;
  final ProductVariant variant;

  /// "Masglo Esmalte · Rojo".
  String get name => [
    [product.brand, product.name].where((s) => s.isNotEmpty).join(' '),
    if (variant.name.isNotEmpty) variant.name,
  ].join(' · ');

  bool matches(String query) => Product(
    name: product.name,
    brand: product.brand,
    category: product.category,
    description: product.description,
    variants: [variant],
  ).matches(query);

  static List<StockItem> of(Iterable<Product> products) => [
    for (final product in products)
      for (final variant in product.variants) StockItem(product, variant),
  ];

  /// La variante del código leído. Un UPC-A puede llegar con un cero de más
  /// al comienzo (EAN-13), según el lector.
  static StockItem? byBarcode(Iterable<StockItem> items, String code) {
    String plain(String code) {
      final clean = code.replaceAll(RegExp(r'\s'), '').toLowerCase();
      return clean.length == 13 && clean.startsWith('0') ? clean.substring(1) : clean;
    }

    final wanted = plain(code);
    if (wanted.isEmpty) return null;
    for (final item in items) {
      if (item.variant.barcode.isNotEmpty && plain(item.variant.barcode) == wanted) return item;
    }
    return null;
  }
}
