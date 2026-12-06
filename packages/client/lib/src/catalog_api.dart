import 'package:shared/shared.dart';

import 'api_client.dart';

/// Catálogo público: `/api/catalog/...`. Solo lo publicado y visible; no
/// pide sesión.
class CatalogApi {
  CatalogApi(this._api);

  final ApiClient _api;

  static const _base = '/api/catalog/services';

  /// Tarjetas en el orden del catálogo. [query] busca en nombre, descripción,
  /// categoría y extras; [category] filtra por una categoría exacta.
  Future<List<CatalogCard>> services({String query = '', String? category}) async {
    final params = {
      if (query.trim().isNotEmpty) 'q': query.trim(),
      if (category != null && category.isNotEmpty) 'category': category,
    };
    final path = params.isEmpty ? _base : '$_base?${Uri(queryParameters: params).query}';
    return [
      for (final json in (await _api.get(path)).body! as List<Object?>)
        CatalogCard.fromJson(json! as Map<String, Object?>),
    ];
  }

  /// Detalle con secciones, extras y recomendados. `404` si ya no está publicado.
  Future<ServiceDetail> service(String id) async => ServiceDetail.fromJson((await _api.get('$_base/$id')).json);
}
