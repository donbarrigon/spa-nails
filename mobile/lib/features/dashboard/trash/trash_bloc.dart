import 'package:client/client.dart';
import 'package:shared/shared.dart';

import '../../../core/bloc/bloc.dart';
import '../widgets/dashboard_views.dart';

sealed class TrashEvent {
  const TrashEvent();
}

final class TrashRequested extends TrashEvent {
  const TrashRequested();
}

/// Devuelve el registro a su tabla.
final class TrashRestored extends TrashEvent {
  const TrashRestored(this.item);

  final TrashItem item;
}

/// Lo borra del todo. Solo el rol admin.
final class TrashForceDeleted extends TrashEvent {
  const TrashForceDeleted(this.item);

  final TrashItem item;
}

sealed class TrashState {
  const TrashState();
}

final class TrashLoading extends TrashState {
  const TrashLoading();
}

final class TrashFailed extends TrashState {
  const TrashFailed(this.message);

  final String message;
}

final class TrashLoaded extends TrashState {
  const TrashLoaded(this.items, {this.busy, this.error, this.notice});

  final List<TrashItem> items;

  /// El registro que se está recuperando o borrando.
  final String? busy;
  final String? error;
  final String? notice;
}

/// La papelera: lo que el usuario puede recuperar, lo más reciente primero.
class TrashBloc extends Bloc<TrashEvent, TrashState> {
  TrashBloc(this._api) : super(const TrashLoading()) {
    add(const TrashRequested());
  }

  final TrashApi _api;

  @override
  Stream<TrashState> mapEventToState(TrashEvent event) async* {
    if (event is TrashRequested) {
      if (state is! TrashLoaded) yield const TrashLoading();
      try {
        yield TrashLoaded(await _api.items());
      } on Object catch (e) {
        yield TrashFailed(errorMessage(e));
      }
      return;
    }

    final items = state is TrashLoaded ? (state as TrashLoaded).items : <TrashItem>[];
    final (item, run, notice) = switch (event) {
      TrashRestored(:final item) => (item, () => _api.restore(item.id), '${item.name} se recuperó.'),
      TrashForceDeleted(:final item) => (item, () => _api.forceDelete(item.id), '${item.name} se borró del todo.'),
      TrashRequested() => throw StateError('unreachable'),
    };
    yield TrashLoaded(items, busy: item.id);
    try {
      await run();
      yield TrashLoaded([...items.where((i) => i.id != item.id)], notice: notice);
    } on Object catch (e) {
      yield TrashLoaded(items, error: errorMessage(e));
    }
  }
}
