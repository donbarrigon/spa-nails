import 'bson.dart';

/// Un producto de la tienda. El precio y el código de barras van en sus
/// variantes: siempre tiene al menos una.
final class Product {
  const Product({
    this.id = '',
    required this.name,
    this.brand = '',
    required this.category,
    this.description = '',
    this.forSale = true,
    this.internalUse = false,
    this.expectedServices = 0,
    this.serviceIds = const [],
    this.taxRate = 0,
    this.variants = const [],
    this.images = const [],
    this.publishedAt,
  });

  final String id;
  final String name;
  final String brand;
  final String category;
  final String description;

  /// Se vende en la tienda.
  final bool forSale;

  /// Lo gasta el spa en los servicios.
  final bool internalUse;

  /// Cuántos servicios debería rendir un envase; 0 = no se sabe.
  final int expectedServices;

  /// Los servicios que lo gastan; vacío = todos.
  final List<String> serviceIds;

  /// El porcentaje de IVA (0, 5 o 19); solo se cobra con el IVA encendido.
  final int taxRate;
  final List<ProductVariant> variants;

  /// La galería; la primera es la principal.
  final List<ProductImage> images;

  /// `null` = no se ve en la tienda.
  final DateTime? publishedAt;

  /// Si [query] está en el nombre, la marca, la categoría, la descripción, una
  /// variante o un código de barras. Cada palabra cuenta por aparte, sin
  /// distinguir mayúsculas ni tildes.
  bool matches(String query) {
    final text = foldText(
      [name, brand, category, description, for (final v in variants) '${v.name} ${v.barcode}'].join(' '),
    );
    return foldText(query).split(' ').every(text.contains);
  }

  Map<String, Object?> toJson() => {
    'name': name,
    'brand': brand,
    'category': category,
    'description': description,
    'for_sale': forSale,
    'internal_use': internalUse,
    'expected_services': expectedServices,
    'service_ids': serviceIds,
    'tax_rate': taxRate,
    'variants': [for (final v in variants) v.toJson()],
  };

  factory Product.fromJson(Map<String, Object?> json) => Product(
    id: readId(json['id']),
    name: json['name'] as String? ?? '',
    brand: json['brand'] as String? ?? '',
    category: json['category'] as String? ?? '',
    description: json['description'] as String? ?? '',
    forSale: json['for_sale'] as bool? ?? true,
    internalUse: json['internal_use'] as bool? ?? false,
    expectedServices: json['expected_services'] as int? ?? 0,
    serviceIds: [for (final id in json['service_ids'] as List<Object?>? ?? const []) readId(id)],
    taxRate: json['tax_rate'] as int? ?? 0,
    variants: [
      for (final v in json['variants'] as List<Object?>? ?? const [])
        ProductVariant.fromJson(v! as Map<String, Object?>),
    ],
    images: [
      for (final i in json['images'] as List<Object?>? ?? const []) ProductImage.fromJson(i! as Map<String, Object?>),
    ],
    publishedAt: readDateOrNull(json['published_at']),
  );
}

/// Una presentación del producto (tono, tamaño). [name] va vacío si es la única.
final class ProductVariant {
  const ProductVariant({
    this.id,
    this.name = '',
    this.barcode = '',
    this.price = 0,
    this.stockStore = 0,
    this.stockSpa = 0,
    this.minStore = 0,
    this.minSpa = 0,
    this.averageCost = 0,
    this.lastCost = 0,
  });

  /// `null` = todavía no se guarda.
  final String? id;
  final String name;
  final String barcode;
  final int price;

  /// Lo que hay para vender y lo que el spa tiene en uso.
  final int stockStore;
  final int stockSpa;

  /// Con esto o menos, está por acabarse; 0 = sin aviso.
  final int minStore;
  final int minSpa;

  /// El costo promedio de lo que hay y el de la última compra.
  final int averageCost;
  final int lastCost;

  bool get low => (minStore > 0 && stockStore <= minStore) || (minSpa > 0 && stockSpa <= minSpa);

  Map<String, Object?> toJson() => {'id': id, 'name': name, 'barcode': barcode, 'price': price};

  factory ProductVariant.fromJson(Map<String, Object?> json) => ProductVariant(
    id: readId(json['id']),
    name: json['name'] as String? ?? '',
    barcode: json['barcode'] as String? ?? '',
    price: json['price'] as int? ?? 0,
    stockStore: json['stock_store'] as int? ?? 0,
    stockSpa: json['stock_spa'] as int? ?? 0,
    minStore: json['min_store'] as int? ?? 0,
    minSpa: json['min_spa'] as int? ?? 0,
    averageCost: json['average_cost'] as int? ?? 0,
    lastCost: json['last_cost'] as int? ?? 0,
  );
}

/// Una foto de la galería; con [variantId], la de esa variante.
final class ProductImage {
  const ProductImage({required this.path, required this.url, this.variantId});

  final String path;
  final String url;
  final String? variantId;

  Map<String, Object?> toJson() => {'path': path, 'variant_id': variantId};

  factory ProductImage.fromJson(Map<String, Object?> json) => ProductImage(
    path: json['path'] as String? ?? '',
    url: json['url'] as String? ?? '',
    variantId: json['variant_id'] == null ? null : readId(json['variant_id']),
  );
}

/// [text] en minúsculas, sin tildes y con un solo espacio entre palabras.
String foldText(String text) {
  const from = 'áéíóúüñ', to = 'aeiouun';
  final buffer = StringBuffer();
  for (final char in text.toLowerCase().trim().split(RegExp(r'\s+')).join(' ').split('')) {
    final i = from.indexOf(char);
    buffer.write(i < 0 ? char : to[i]);
  }
  return buffer.toString();
}

/// Los productos con un nombre casi igual a [name], para no crearlo dos veces.
List<Product> similarProducts(String name, Iterable<Product> products) {
  final target = _pairs(name);
  if (target.length < 2) return const [];
  return [
    for (final product in products)
      if (_likeness(target, _pairs(product.name)) >= 0.7) product,
  ];
}

Set<String> _pairs(String text) {
  final folded = foldText(text);
  return {for (var i = 0; i + 2 <= folded.length; i++) folded.substring(i, i + 2)};
}

/// De 0 a 1, cuánto comparten dos textos (coeficiente de Dice).
double _likeness(Set<String> a, Set<String> b) => b.isEmpty ? 0 : 2 * a.intersection(b).length / (a.length + b.length);
