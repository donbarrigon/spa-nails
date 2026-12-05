import 'package:client/client.dart';
import 'package:shared/shared.dart';

import '../../../core/bloc/bloc.dart';
import '../widgets/dashboard_views.dart';

sealed class ExtrasEvent {
  const ExtrasEvent();
}

final class ExtrasRequested extends ExtrasEvent {
  const ExtrasRequested();
}

/// Manda el extra a la papelera.
final class ExtraDeleted extends ExtrasEvent {
  const ExtraDeleted(this.extra);

  final Extra extra;
}

sealed class ExtrasState {
  const ExtrasState();
}

final class ExtrasLoading extends ExtrasState {
  const ExtrasLoading();
}

final class ExtrasFailed extends ExtrasState {
  const ExtrasFailed(this.message);

  final String message;
}

final class ExtrasLoaded extends ExtrasState {
  const ExtrasLoaded(this.extras, {this.error, this.notice});

  final List<Extra> extras;
  final String? error;
  final String? notice;
}

/// Los extras del catálogo, por nombre. Crear y editar van en un diálogo
/// (ver `ExtraDialog`), que al terminar pide recargar.
class ExtrasBloc extends Bloc<ExtrasEvent, ExtrasState> {
  ExtrasBloc(this._api) : super(const ExtrasLoading()) {
    add(const ExtrasRequested());
  }

  final CatalogAdminApi _api;

  @override
  Stream<ExtrasState> mapEventToState(ExtrasEvent event) async* {
    switch (event) {
      case ExtrasRequested():
        if (state is! ExtrasLoaded) yield const ExtrasLoading();
        try {
          yield ExtrasLoaded(await _api.extras());
        } on Object catch (e) {
          yield ExtrasFailed(errorMessage(e));
        }
      case ExtraDeleted(:final extra):
        final extras = state is ExtrasLoaded ? (state as ExtrasLoaded).extras : <Extra>[];
        try {
          await _api.deleteExtra(extra.id);
          yield ExtrasLoaded([
            ...extras.where((e) => e.id != extra.id),
          ], notice: '${extra.name} se envió a la papelera.');
        } on Object catch (e) {
          yield ExtrasLoaded(extras, error: errorMessage(e));
        }
    }
  }
}
