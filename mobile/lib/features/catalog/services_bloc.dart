import 'package:client/client.dart';
import 'package:shared/shared.dart';

import '../../core/bloc/bloc.dart';
import '../dashboard/widgets/dashboard_views.dart' show errorMessage;

sealed class ServicesEvent {
  const ServicesEvent();
}

/// Carga (o recarga) el catálogo con la búsqueda y el filtro actuales.
final class ServicesRequested extends ServicesEvent {
  const ServicesRequested();
}

final class ServicesSearched extends ServicesEvent {
  const ServicesSearched(this.query);

  final String query;
}

/// [category] `null` = todas.
final class ServicesFiltered extends ServicesEvent {
  const ServicesFiltered(this.category);

  final String? category;
}

sealed class ServicesState {
  const ServicesState();
}

final class ServicesLoading extends ServicesState {
  const ServicesLoading();
}

final class ServicesFailed extends ServicesState {
  const ServicesFailed(this.message);

  final String message;
}

final class ServicesLoaded extends ServicesState {
  const ServicesLoaded({
    required this.cards,
    required this.categories,
    this.query = '',
    this.category,
    this.searching = false,
    this.error,
  });

  final List<CatalogCard> cards;

  /// Las de todo el catálogo, no solo las del resultado: los chips no
  /// desaparecen al buscar.
  final List<String> categories;
  final String query;
  final String? category;

  /// Buscando con un filtro nuevo; [cards] son las del anterior.
  final bool searching;
  final String? error;

  bool get filtered => query.trim().isNotEmpty || category != null;
}

/// El catálogo que ve el cliente. La búsqueda la hace el backend, porque
/// también busca en los extras de cada servicio.
class ServicesBloc extends Bloc<ServicesEvent, ServicesState> {
  ServicesBloc(this._api) : super(const ServicesLoading()) {
    add(const ServicesRequested());
  }

  final CatalogApi _api;

  var _query = '';
  String? _category;
  var _categories = <String>[];

  @override
  Stream<ServicesState> mapEventToState(ServicesEvent event) async* {
    switch (event) {
      case ServicesRequested():
        break;
      case ServicesSearched(:final query):
        if (query.trim() == _query.trim()) return;
        _query = query;
      case ServicesFiltered(:final category):
        if (category == _category) return;
        _category = category;
    }

    final previous = state;
    if (previous is ServicesLoaded) {
      yield ServicesLoaded(
        cards: previous.cards,
        categories: _categories,
        query: _query,
        category: _category,
        searching: true,
      );
    } else {
      yield const ServicesLoading();
    }

    try {
      final cards = await _api.services(query: _query, category: _category);
      if (_categories.isEmpty && _query.trim().isEmpty && _category == null) {
        _categories = {for (final card in cards) card.category}.where((c) => c.isNotEmpty).toList()..sort();
      }
      yield ServicesLoaded(cards: cards, categories: _categories, query: _query, category: _category);
    } on Object catch (e) {
      yield previous is ServicesLoaded
          ? ServicesLoaded(
              cards: previous.cards,
              categories: _categories,
              query: _query,
              category: _category,
              error: errorMessage(e),
            )
          : ServicesFailed(errorMessage(e));
    }
  }
}
