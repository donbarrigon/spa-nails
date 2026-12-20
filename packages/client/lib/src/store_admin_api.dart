import 'dart:typed_data';

import 'package:shared/shared.dart';

import 'api_client.dart';

/// Productos, inventario y compras de la tienda en el dashboard.
class StoreAdminApi {
  StoreAdminApi(this._api);

  final ApiClient _api;

  /// Todos los productos por nombre, también los borradores.
  Future<List<Product>> products() async => [
    for (final json in (await _api.get('/api/admin/products')).body! as List<Object?>)
      Product.fromJson(json! as Map<String, Object?>),
  ];

  /// Crea ([id] null) o edita un producto: las variantes que falten van a la
  /// papelera.
  Future<Product> saveProduct(Product product, {String? id}) async => Product.fromJson(
    (id == null
            ? await _api.post('/api/admin/products', product.toJson())
            : await _api.put('/api/admin/products/$id', product.toJson()))
        .json,
  );

  Future<void> deleteProduct(String id) async => _api.delete('/api/admin/products/$id');

  Future<Product> publishProduct(String id, {required bool publish}) async => Product.fromJson(
    (publish
            ? await _api.post('/api/admin/products/$id/publication', const {})
            : await _api.delete('/api/admin/products/$id/publication'))
        .json,
  );

  /// Agrega una foto al final de la galería (JPG, PNG o WebP de hasta 5 MB).
  Future<Product> addProductImage(String id, Uint8List bytes, String filename) async => Product.fromJson(
    (await _api.upload(
      '/api/admin/products/$id/images',
      method: 'POST',
      field: 'image',
      bytes: bytes,
      filename: filename,
    )).json,
  );

  /// Deja la galería como [images]: en ese orden, y borra las que falten.
  Future<Product> saveProductImages(String id, List<ProductImage> images) async => Product.fromJson(
    (await _api.put('/api/admin/products/$id/images', {
      'images': [for (final image in images) image.toJson()],
    })).json,
  );

  Future<List<StockMovement>> movements(String variantId) async => [
    for (final json in (await _api.get('/api/admin/product-variants/$variantId/movements')).body! as List<Object?>)
      StockMovement.fromJson(json! as Map<String, Object?>),
  ];

  /// Ajusta a mano: en [StockKind.count], [quantity] es lo que se contó; en
  /// las demás, lo que sale. Responde la variante.
  Future<ProductVariant> adjustStock(
    String variantId, {
    required StockLocation location,
    required StockKind kind,
    required int quantity,
    required String reason,
  }) async => ProductVariant.fromJson(
    (await _api.post('/api/admin/product-variants/$variantId/movements', {
      'location': location.value,
      'kind': kind.value,
      'quantity': quantity,
      'reason': reason.trim(),
    })).json,
  );

  Future<ProductVariant> saveMinimums(String variantId, {required int store, required int spa}) async =>
      ProductVariant.fromJson(
        (await _api.put('/api/admin/product-variants/$variantId/minimums', {'store': store, 'spa': spa})).json,
      );

  Future<List<Supplier>> suppliers() async => [
    for (final json in (await _api.get('/api/admin/suppliers')).body! as List<Object?>)
      Supplier.fromJson(json! as Map<String, Object?>),
  ];

  Future<Supplier> saveSupplier(Supplier supplier, {String? id}) async => Supplier.fromJson(
    (id == null
            ? await _api.post('/api/admin/suppliers', supplier.toJson())
            : await _api.put('/api/admin/suppliers/$id', supplier.toJson()))
        .json,
  );

  Future<void> deleteSupplier(String id) async => _api.delete('/api/admin/suppliers/$id');

  Future<List<PurchaseOrder>> purchaseOrders() async => [
    for (final json in (await _api.get('/api/admin/purchase-orders')).body! as List<Object?>)
      PurchaseOrder.fromJson(json! as Map<String, Object?>),
  ];

  Future<PurchaseOrder> savePurchaseOrder(PurchaseOrder order, {String? id}) async => PurchaseOrder.fromJson(
    (id == null
            ? await _api.post('/api/admin/purchase-orders', order.toJson())
            : await _api.put('/api/admin/purchase-orders/$id', order.toJson()))
        .json,
  );

  /// Deja de esperar lo que falta, o ([closed] false) la vuelve a abrir.
  Future<PurchaseOrder> closePurchaseOrder(String id, {required bool closed}) async => PurchaseOrder.fromJson(
    (closed
            ? await _api.post('/api/admin/purchase-orders/$id/closure', const {})
            : await _api.delete('/api/admin/purchase-orders/$id/closure'))
        .json,
  );

  Future<void> deletePurchaseOrder(String id) async => _api.delete('/api/admin/purchase-orders/$id');

  /// Las últimas compras, las abiertas primero.
  Future<List<Purchase>> purchases() async => [
    for (final json in (await _api.get('/api/admin/purchases')).body! as List<Object?>)
      Purchase.fromJson(json! as Map<String, Object?>),
  ];

  Future<Purchase> purchase(String id) async => Purchase.fromJson((await _api.get('/api/admin/purchases/$id')).json);

  /// Abre un ingreso ([id] null) o cambia los datos de la factura.
  Future<Purchase> savePurchase(Purchase purchase, {String? id}) async => Purchase.fromJson(
    (id == null
            ? await _api.post('/api/admin/purchases', purchase.toJson())
            : await _api.put('/api/admin/purchases/$id', purchase.toJson()))
        .json,
  );

  /// Descarta un ingreso que nunca se terminó.
  Future<void> discardPurchase(String id) async => _api.delete('/api/admin/purchases/$id');

  /// Agrega un producto; si ya está, suma a su línea.
  Future<Purchase> addPurchaseLine(String id, String variantId, int quantity, int unitCost) async => Purchase.fromJson(
    (await _api.post('/api/admin/purchases/$id/lines', {
      'variant_id': variantId,
      'quantity': quantity,
      'unit_cost': unitCost,
    })).json,
  );

  Future<Purchase> setPurchaseLine(String lineId, int quantity, int unitCost) async => Purchase.fromJson(
    (await _api.put('/api/admin/purchase-lines/$lineId', {'quantity': quantity, 'unit_cost': unitCost})).json,
  );

  Future<Purchase> removePurchaseLine(String lineId) async =>
      Purchase.fromJson((await _api.delete('/api/admin/purchase-lines/$lineId')).json);

  /// Termina el ingreso (entran las existencias) o lo reabre, solo el admin.
  Future<Purchase> closePurchase(String id, {required bool closed}) async => Purchase.fromJson(
    (closed
            ? await _api.post('/api/admin/purchases/$id/closure', const {})
            : await _api.delete('/api/admin/purchases/$id/closure'))
        .json,
  );

  /// Continúa el ingreso que otra persona dejó abierto.
  Future<Purchase> takePurchase(String id) async =>
      Purchase.fromJson((await _api.post('/api/admin/purchases/$id/holder', const {})).json);

  /// Sube la foto o el PDF de la factura (hasta 10 MB).
  Future<Purchase> uploadPurchaseFile(String id, Uint8List bytes, String filename) async => Purchase.fromJson(
    (await _api.upload('/api/admin/purchases/$id/file', field: 'file', bytes: bytes, filename: filename)).json,
  );

  /// Los productos de uso interno y el personal, para pedir y abrir envases.
  Future<Supplies> supplies() async => Supplies.fromJson((await _api.get('/api/admin/supplies')).json);

  /// Los pedidos internos, los más nuevos primero: todos para el encargado;
  /// para los demás, los propios.
  Future<List<InternalOrder>> internalOrders() async => [
    for (final json in (await _api.get('/api/admin/internal-orders')).body! as List<Object?>)
      InternalOrder.fromJson(json! as Map<String, Object?>),
  ];

  /// Pide [quantities] (variante → cantidad) a la tienda.
  Future<InternalOrder> requestSupplies(Map<String, int> quantities, {String note = ''}) async =>
      InternalOrder.fromJson(
        (await _api.post('/api/admin/internal-orders', {'note': note.trim(), 'lines': _quantities(quantities)})).json,
      );

  /// Aprueba el pedido con [quantities]; lo que no venga no se aprueba.
  Future<InternalOrder> approveInternalOrder(String id, Map<String, int> quantities, {String note = ''}) async =>
      InternalOrder.fromJson(
        (await _api.put('/api/admin/internal-orders/$id/decision', {
          'approve': true,
          'note': note.trim(),
          'lines': _quantities(quantities),
        })).json,
      );

  Future<InternalOrder> rejectInternalOrder(String id, String note) async => InternalOrder.fromJson(
    (await _api.put('/api/admin/internal-orders/$id/decision', {'approve': false, 'note': note.trim()})).json,
  );

  /// Entrega lo aprobado: sale de la tienda y entra al spa.
  Future<InternalOrder> deliverInternalOrder(String id) async =>
      InternalOrder.fromJson((await _api.post('/api/admin/internal-orders/$id/delivery', const {})).json);

  /// Devuelve a la tienda [quantity] sin abrir.
  Future<InternalOrder> returnSupplies(String id, String variantId, int quantity) async => InternalOrder.fromJson(
    (await _api.post('/api/admin/internal-orders/$id/returns', {'variant_id': variantId, 'quantity': quantity})).json,
  );

  Future<void> cancelInternalOrder(String id) async => _api.delete('/api/admin/internal-orders/$id');

  /// Los envases abiertos y los últimos terminados.
  Future<List<SupplyContainer>> containers() async => [
    for (final json in (await _api.get('/api/admin/containers')).body! as List<Object?>)
      SupplyContainer.fromJson(json! as Map<String, Object?>),
  ];

  /// Empieza un envase; [userId] null = lo usa todo el spa.
  Future<SupplyContainer> openContainer(String variantId, {String? userId}) async => SupplyContainer.fromJson(
    (await _api.post('/api/admin/containers', {'variant_id': variantId, 'user_id': userId})).json,
  );

  Future<SupplyContainer> finishContainer(String id) async =>
      SupplyContainer.fromJson((await _api.post('/api/admin/containers/$id/completion', const {})).json);

  /// Deshace la apertura de un envase abierto por error.
  Future<void> undoContainer(String id) async => _api.delete('/api/admin/containers/$id');

  static List<Map<String, Object?>> _quantities(Map<String, int> quantities) => [
    for (final MapEntry(:key, :value) in quantities.entries) {'variant_id': key, 'quantity': value},
  ];
}
