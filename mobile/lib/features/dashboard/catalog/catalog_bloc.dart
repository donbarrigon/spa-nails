import 'package:client/client.dart';
import 'package:shared/shared.dart';

import '../../../core/bloc/bloc.dart';
import '../widgets/dashboard_views.dart';

sealed class CatalogEvent {
  const CatalogEvent();
}

/// Carga (o recarga) los servicios.
final class CatalogRequested extends CatalogEvent {
  const CatalogRequested();
}

/// Mueve un servicio de la posición [from] a [to] (contada ya sin él) y
/// guarda el orden.
final class CatalogReordered extends CatalogEvent {
  const CatalogReordered(this.from, this.to);

  final int from;
  final int to;
}

/// Publica el último borrador guardado del servicio [id].
final class CatalogPublished extends CatalogEvent {
  const CatalogPublished(this.id);

  final String id;
}

sealed class CatalogState {
  const CatalogState();
}

final class CatalogLoading extends CatalogState {
  const CatalogLoading();
}

final class CatalogFailed extends CatalogState {
  const CatalogFailed(this.message);

  final String message;
}

final class CatalogLoaded extends CatalogState {
  const CatalogLoaded(this.services, {this.saving = false, this.error});

  final List<Service> services;

  /// Guardando el orden nuevo o publicando.
  final bool saving;
  final String? error;
}

/// Lista del catálogo en su orden. Al reordenar se ve el cambio al momento;
/// si el backend lo rechaza, vuelve al orden de antes.
class CatalogBloc extends Bloc<CatalogEvent, CatalogState> {
  CatalogBloc(this._api) : super(const CatalogLoading()) {
    add(const CatalogRequested());
  }

  final CatalogAdminApi _api;

  @override
  Stream<CatalogState> mapEventToState(CatalogEvent event) async* {
    switch (event) {
      case CatalogRequested():
        if (state is! CatalogLoaded) yield const CatalogLoading();
        try {
          yield CatalogLoaded(await _api.services());
        } on Object catch (e) {
          yield CatalogFailed(errorMessage(e));
        }
      case CatalogReordered(:final from, :final to):
        if (state case CatalogLoaded(:final services) when from != to) {
          final reordered = [...services];
          reordered.insert(to, reordered.removeAt(from));
          yield CatalogLoaded(reordered, saving: true);
          try {
            await _api.reorder([for (final service in reordered) service.id]);
            yield CatalogLoaded(reordered);
          } on Object catch (e) {
            yield CatalogLoaded(services, error: errorMessage(e));
          }
        }
      case CatalogPublished(:final id):
        if (state case CatalogLoaded(:final services) when !(state as CatalogLoaded).saving) {
          yield CatalogLoaded(services, saving: true);
          try {
            final published = await _api.publish(id);
            yield CatalogLoaded([for (final service in services) service.id == id ? published : service]);
          } on Object catch (e) {
            yield CatalogLoaded(services, error: errorMessage(e));
          }
        }
    }
  }
}
