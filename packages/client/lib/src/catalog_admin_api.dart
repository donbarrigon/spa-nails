import 'dart:typed_data';

import 'package:shared/shared.dart';

import 'api_client.dart';

/// Las imágenes de un servicio, cada una con su ruta.
enum ServiceImage {
  /// Cabecera del detalle e imagen de la tarjeta.
  banner('banner-image'),

  /// Fondo de la página del detalle.
  page('page-image');

  const ServiceImage(this.path);

  final String path;
}

/// Dashboard del catálogo: `/api/admin/catalog/...`. Cada ruta revisa su
/// policy en el backend (`403` sin el permiso).
class CatalogAdminApi {
  CatalogAdminApi(this._api);

  final ApiClient _api;

  static const _base = '/api/admin/catalog';

  /// Todos los servicios en el orden del catálogo, con borrador y publicado.
  Future<List<Service>> services() async => [
    for (final json in (await _api.get('$_base/services')).body! as List<Object?>)
      Service.fromJson(json! as Map<String, Object?>),
  ];

  Future<Service> service(String id) async => Service.fromJson((await _api.get('$_base/services/$id')).json);

  /// Crea el borrador al final del catálogo. `422` con los errores por campo
  /// (`sections.2.steps`).
  Future<Service> createService(ServiceContent draft) async =>
      Service.fromJson((await _api.post('$_base/services', draft.toJson())).json);

  /// Cambia solo el borrador: los clientes siguen viendo lo publicado.
  Future<Service> updateService(String id, ServiceContent draft) async =>
      Service.fromJson((await _api.put('$_base/services/$id', draft.toJson())).json);

  /// Manda el servicio a la papelera.
  Future<void> deleteService(String id) => _api.delete('$_base/services/$id');

  /// Pasa el borrador al catálogo público. Pide `services.publish`.
  Future<Service> publish(String id) async =>
      Service.fromJson((await _api.post('$_base/services/$id/publication')).json);

  /// Quita el servicio del catálogo público; el borrador se conserva.
  Future<Service> unpublish(String id) async =>
      Service.fromJson((await _api.delete('$_base/services/$id/publication')).json);

  /// Sube la imagen [slot] al borrador (JPG, PNG o WebP de hasta 5 MB). El
  /// cliente la ve al publicar. `422` si el archivo no sirve.
  Future<Service> uploadImage(String id, ServiceImage slot, Uint8List bytes, String filename) async => Service.fromJson(
    (await _api.upload('$_base/services/$id/${slot.path}', field: 'image', bytes: bytes, filename: filename)).json,
  );

  /// Quita la imagen [slot] del borrador.
  Future<Service> deleteImage(String id, ServiceImage slot) async =>
      Service.fromJson((await _api.delete('$_base/services/$id/${slot.path}')).json);

  /// El borrador con la misma forma que el detalle público.
  Future<ServiceDetail> preview(String id) async =>
      ServiceDetail.fromJson((await _api.get('$_base/services/$id/preview')).json);

  /// Guarda el orden: todos los servicios, cada uno una vez.
  Future<void> reorder(List<String> ids) => _api.put('$_base/service-order', {'ids': ids});

  Future<List<SectionTemplate>> templates() async => [
    for (final json in (await _api.get('$_base/templates')).body! as List<Object?>)
      SectionTemplate.fromJson(json! as Map<String, Object?>),
  ];

  Future<List<Extra>> extras() async => [
    for (final json in (await _api.get('$_base/extras')).body! as List<Object?>)
      Extra.fromJson(json! as Map<String, Object?>),
  ];

  Future<Extra> createExtra(Extra extra) async =>
      Extra.fromJson((await _api.post('$_base/extras', extra.toJson())).json);

  Future<Extra> updateExtra(Extra extra) async =>
      Extra.fromJson((await _api.put('$_base/extras/${extra.id}', extra.toJson())).json);

  /// Manda el extra a la papelera: los servicios que lo tenían dejan de mostrarlo.
  Future<void> deleteExtra(String id) => _api.delete('$_base/extras/$id');
}

/// Papelera: `/api/admin/trash`. Muestra solo lo que el usuario puede
/// recuperar; borrar del todo es solo del rol admin.
class TrashApi {
  TrashApi(this._api);

  final ApiClient _api;

  /// Lo más reciente primero. [entity] filtra por tabla (`services`, `extras`, `users`).
  Future<List<TrashItem>> items({String? entity}) async => [
    for (final json
        in (await _api.get(entity == null ? '/api/admin/trash' : '/api/admin/trash?entity=$entity')).body!
            as List<Object?>)
      TrashItem.fromJson(json! as Map<String, Object?>),
  ];

  /// Devuelve el registro a su tabla. `409` si otro ya usa uno de sus datos únicos.
  Future<void> restore(String id) => _api.post('/api/admin/trash/$id/restoration');

  /// Lo borra del todo: ya no se puede recuperar.
  Future<void> forceDelete(String id) => _api.delete('/api/admin/trash/$id');
}
