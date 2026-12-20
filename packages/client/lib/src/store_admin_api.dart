import 'dart:typed_data';

import 'package:shared/shared.dart';

import 'api_client.dart';

/// Productos de la tienda en el dashboard.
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
}
