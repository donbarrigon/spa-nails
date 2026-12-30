import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../products/product_widgets.dart';
import 'barcode_scanner.dart';

/// Busca una variante por nombre, marca, descripción o código de barras, con
/// la cámara o con un lector (que escribe el código y Enter). [onMissing]
/// recibe el código leído que no es de ningún producto.
class StockItemSearch extends StatefulWidget {
  const StockItemSearch({
    super.key,
    required this.items,
    required this.onPicked,
    required this.onMissing,
    this.enabled = true,
    this.describe,
  });

  final List<StockItem> items;
  final ValueChanged<StockItem> onPicked;
  final ValueChanged<String> onMissing;
  final bool enabled;

  /// El texto bajo cada resultado; por defecto, lo que hay en tienda y spa.
  final String Function(StockItem item)? describe;

  @override
  State<StockItemSearch> createState() => _StockItemSearchState();
}

class _StockItemSearchState extends State<StockItemSearch> {
  final _query = TextEditingController();
  final _focus = FocusNode();

  @override
  void dispose() {
    _query.dispose();
    _focus.dispose();
    super.dispose();
  }

  void _pick(StockItem item) {
    setState(_query.clear);
    widget.onPicked(item);
  }

  void _code(String code) {
    final item = StockItem.byBarcode(widget.items, code);
    if (item != null) return _pick(item);
    setState(_query.clear);
    widget.onMissing(code);
  }

  void _submitted(String text) {
    final query = text.trim();
    if (query.isEmpty) return;
    final item = StockItem.byBarcode(widget.items, query);
    final found = [
      for (final i in widget.items)
        if (i.matches(query)) i,
    ];
    if (item != null) {
      _pick(item);
    } else if (found.length == 1) {
      _pick(found.single);
    } else if (found.isEmpty && RegExp(r'^\d{6,}$').hasMatch(query)) {
      _code(query);
    }
    // El lector sigue escribiendo aquí el próximo código.
    _focus.requestFocus();
  }

  @override
  Widget build(BuildContext context) {
    final query = _query.text.trim();
    final found = query.isEmpty
        ? const <StockItem>[]
        : [
            for (final item in widget.items)
              if (item.matches(query)) item,
          ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TextField(
          controller: _query,
          focusNode: _focus,
          enabled: widget.enabled,
          textInputAction: TextInputAction.search,
          decoration: InputDecoration(
            labelText: 'Agregar producto',
            hintText: 'Escanea o busca por nombre o marca',
            suffixIcon: ScanButton(onScanned: _code),
          ),
          onChanged: (_) => setState(() {}),
          onSubmitted: _submitted,
        ),
        for (final item in found.take(8))
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: ProductThumb(url: item.product.images.firstOrNull?.url ?? '', size: 40),
            title: Text(item.name),
            subtitle: Text(
              widget.describe?.call(item) ?? '${item.variant.stockStore} en tienda · ${item.variant.stockSpa} en spa',
            ),
            onTap: () => _pick(item),
          ),
        if (query.isNotEmpty && found.isEmpty)
          const Padding(padding: EdgeInsets.only(top: 8), child: Text('Ningún producto coincide.')),
        if (found.length > 8) Text('Y ${found.length - 8} más: escribe algo más para encontrarlo.'),
      ],
    );
  }
}
