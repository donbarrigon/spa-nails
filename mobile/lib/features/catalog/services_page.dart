import 'dart:async';

import 'package:flutter/material.dart';

import '../../components/app_top_bar.dart';
import '../../components/message_banner.dart';
import '../../components/page_body.dart';
import '../../core/bloc/bloc_provider.dart';
import '../../core/bloc/bloc_widgets.dart';
import '../../core/deps.dart';
import '../../core/layout.dart';
import '../dashboard/widgets/dashboard_views.dart' show EmptyView, FailureView;
import 'service_card_tile.dart';
import 'service_detail_page.dart';
import 'services_bloc.dart';

/// El catálogo de servicios publicados, con búsqueda y chips de categoría.
/// Lo ve cualquiera, con o sin sesión.
class ServicesPage extends StatelessWidget {
  const ServicesPage({super.key});

  @override
  Widget build(BuildContext context) =>
      BlocProvider(create: () => ServicesBloc(AppDeps.of(context).catalogApi), child: const _ServicesView());
}

class _ServicesView extends StatefulWidget {
  const _ServicesView();

  @override
  State<_ServicesView> createState() => _ServicesViewState();
}

class _ServicesViewState extends State<_ServicesView> {
  final _search = TextEditingController();
  Timer? _debounce;

  ServicesBloc get _bloc => BlocProvider.of<ServicesBloc>(context);

  /// Busca cuando se deja de escribir, no con cada letra.
  void _onSearchChanged(String query) {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 350), () => _bloc.add(ServicesSearched(query)));
  }

  void _clearSearch() {
    _debounce?.cancel();
    _search.clear();
    _bloc.add(const ServicesSearched(''));
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _search.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppTopBar(title: 'Servicios', showMenu: true),
    body: BlocBuilder<ServicesState>(
      bloc: _bloc,
      builder: (context, state) => switch (state) {
        ServicesLoading() => const Center(child: CircularProgressIndicator()),
        ServicesFailed(:final message) => FailureView(
          message: message,
          onRetry: () => _bloc.add(const ServicesRequested()),
        ),
        ServicesLoaded() => RefreshIndicator(
          onRefresh: () async {
            _bloc.add(const ServicesRequested());
            await _bloc.stream.firstWhere((s) => s is! ServicesLoaded || !s.searching);
          },
          child: _list(context, state),
        ),
      },
    ),
  );

  /// Con el mismo ancho que las demás pantallas ([PageBody]): una columna en
  /// celular y dos desde tablet, para que se lea como una lista que baja.
  Widget _list(BuildContext context, ServicesLoaded state) => PageBody(
    spacing: 12,
    children: [
      SearchBar(
        controller: _search,
        hintText: 'Buscar servicio, categoría o extra',
        leading: const Icon(Icons.search),
        trailing: [
          if (_search.text.isNotEmpty)
            IconButton(tooltip: 'Borrar búsqueda', icon: const Icon(Icons.close), onPressed: _clearSearch),
        ],
        elevation: const WidgetStatePropertyAll(0),
        onChanged: (query) {
          setState(() {}); // muestra u oculta la X
          _onSearchChanged(query);
        },
        onSubmitted: (query) {
          _debounce?.cancel();
          _bloc.add(ServicesSearched(query));
        },
      ),
      if (state.categories.isNotEmpty)
        SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: Row(
            spacing: 8,
            children: [
              ChoiceChip(
                label: const Text('Todas'),
                selected: state.category == null,
                onSelected: (_) => _bloc.add(const ServicesFiltered(null)),
              ),
              for (final category in state.categories)
                ChoiceChip(
                  label: Text(category),
                  selected: state.category == category,
                  onSelected: (selected) => _bloc.add(ServicesFiltered(selected ? category : null)),
                ),
            ],
          ),
        ),
      SizedBox(height: 4, child: state.searching ? const LinearProgressIndicator() : null),
      if (state.error case final error?) MessageBanner(error),
      if (state.cards.isEmpty)
        EmptyView(
          icon: Icons.search_off,
          message: state.filtered
              ? 'No encontramos servicios con esa búsqueda.'
              : 'Todavía no hay servicios publicados.',
        )
      else
        LayoutBuilder(builder: (context, constraints) => _grid(context, state, width: constraints.maxWidth)),
    ],
  );

  /// Tarjetas en hasta dos columnas del mismo ancho; las destacadas ocupan
  /// la fila entera.
  Widget _grid(BuildContext context, ServicesLoaded state, {required double width}) {
    const spacing = 16.0;
    // El mismo corte que la web (`catalog.css`): dos columnas desde tablet.
    final columns = context.windowSize == WindowSize.compact ? 1 : 2;
    final column = (width - spacing * (columns - 1)) / columns;

    return Wrap(
      spacing: spacing,
      runSpacing: spacing,
      children: [
        for (final card in state.cards)
          SizedBox(
            width: card.card.featured ? width : column,
            child: ServiceCardTile(
              card: card,
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => ServiceDetailPage(serviceId: card.id, title: card.name),
                ),
              ),
            ),
          ),
      ],
    );
  }
}
