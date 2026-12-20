import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import 'product_editor_page.dart';
import 'product_widgets.dart';

enum _Filter {
  all('Todos'),
  published('En la tienda'),
  draft('Sin publicar'),
  internal('Uso interno');

  const _Filter(this.label);

  final String label;

  bool accepts(Product product) => switch (this) {
    all => true,
    published => product.publishedAt != null,
    draft => product.forSale && product.publishedAt == null,
    internal => product.internalUse,
  };
}

/// Los productos de la tienda y los que gasta el spa.
class ProductsPage extends StatefulWidget {
  const ProductsPage({super.key});

  @override
  State<ProductsPage> createState() => _ProductsPageState();
}

class _ProductsPageState extends State<ProductsPage> {
  late Future<List<Product>> _products = _load();
  var _query = '';
  var _filter = _Filter.all;

  Future<List<Product>> _load() => AppDeps.of(context).storeAdminApi.products();

  void _reload() => setState(() {
    _products = _load();
  });

  Future<void> _edit(List<Product> all, [Product? product]) async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ProductEditorPage(product: product, products: all),
      ),
    );
    if (mounted) _reload();
  }

  @override
  Widget build(BuildContext context) => FutureBuilder(
    future: _products,
    builder: (context, snapshot) {
      final all = snapshot.data;
      return Scaffold(
        appBar: const AppTopBar(title: 'Productos', showMenu: true),
        floatingActionButton: all != null && userCan(context, 'products.create')
            ? FloatingActionButton.extended(
                icon: const Icon(Icons.add),
                label: const Text('Nuevo producto'),
                onPressed: () => _edit(all),
              )
            : null,
        body: switch (snapshot) {
          AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
          AsyncSnapshot(data: []) => const EmptyView(
            icon: Icons.inventory_2_outlined,
            message: 'Todavía no hay productos.',
          ),
          AsyncSnapshot(:final data?) => _list(context, data),
          _ => const Center(child: CircularProgressIndicator()),
        },
      );
    },
  );

  Widget _list(BuildContext context, List<Product> all) {
    final canUpdate = userCan(context, 'products.update');
    final shown = [
      for (final product in all)
        if (_filter.accepts(product) && product.matches(_query)) product,
    ];
    return PageBody(
      spacing: 8,
      children: [
        AppTextField(
          label: 'Buscar',
          hint: 'Nombre, marca, descripción o código',
          suffix: const Icon(Icons.search),
          onChanged: (value) => setState(() => _query = value),
        ),
        Wrap(
          spacing: 6,
          children: [
            for (final filter in _Filter.values)
              ChoiceChip(
                label: Text(filter.label),
                selected: filter == _filter,
                onSelected: (_) => setState(() => _filter = filter),
              ),
          ],
        ),
        if (shown.isEmpty)
          const EmptyView(icon: Icons.search_off, message: 'Ningún producto coincide.')
        else
          for (final product in shown)
            Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                leading: ProductThumb(url: product.images.firstOrNull?.url ?? ''),
                title: Text(product.name),
                subtitle: Text(
                  [
                    if (product.brand.isNotEmpty) product.brand,
                    product.category,
                    if (product.forSale) _price(product),
                    if (product.variants.length > 1) '${product.variants.length} variantes',
                  ].join(' · '),
                ),
                trailing: _ProductChip(product),
                onTap: canUpdate ? () => _edit(all, product) : null,
              ),
            ),
        const SizedBox(height: 64),
      ],
    );
  }
}

/// "$9.000" o, si sus variantes cambian de precio, "$9.000 a $12.000".
String _price(Product product) {
  final prices = [for (final v in product.variants) v.price]..sort();
  if (prices.isEmpty || prices.last == 0) return 'Sin precio';
  return prices.first == prices.last
      ? formatMoney(prices.first)
      : '${formatMoney(prices.first)} a ${formatMoney(prices.last)}';
}

class _ProductChip extends StatelessWidget {
  const _ProductChip(this.product);

  final Product product;

  @override
  Widget build(BuildContext context) => switch (product) {
    Product(publishedAt: _?) => const StatusChip(label: 'En la tienda', tone: StatusTone.success),
    Product(forSale: false) => const StatusChip(label: 'Uso interno', tone: StatusTone.neutral),
    _ => const StatusChip(label: 'Sin publicar', tone: StatusTone.warning),
  };
}
