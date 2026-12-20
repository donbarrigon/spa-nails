import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import '../widgets/quantity_dialog.dart';
import '../widgets/stock_item_search.dart';

/// Pedirle a la tienda lo que el spa necesita.
class RequestSuppliesPage extends StatefulWidget {
  const RequestSuppliesPage({super.key});

  @override
  State<RequestSuppliesPage> createState() => _RequestSuppliesPageState();
}

class _RequestSuppliesPageState extends State<RequestSuppliesPage> {
  late Future<Supplies> _supplies = _load();
  final _lines = <String, ({StockItem item, int quantity})>{};
  final _note = TextEditingController();
  String? _error;
  var _busy = false;

  Future<Supplies> _load() => AppDeps.of(context).storeAdminApi.supplies();

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _quantity(StockItem item) async {
    final id = item.variant.id!;
    final value = await askQuantity(context, title: item.name, quantity: _lines[id]?.quantity ?? 1);
    if (value != null && mounted) setState(() => _lines[id] = (item: item, quantity: value));
  }

  Future<void> _send() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await AppDeps.of(context).storeAdminApi.requestSupplies({
        for (final MapEntry(:key, :value) in _lines.entries) key: value.quantity,
      }, note: _note.text);
      if (!mounted) return;
      showMessage(context, 'Enviamos el pedido.');
      Navigator.of(context).pop();
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : e.fields.values.first;
      });
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Pedir insumos'),
    body: FutureBuilder(
      future: _supplies,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(
          message: errorMessage(error!),
          onRetry: () => setState(() {
            _supplies = _load();
          }),
        ),
        AsyncSnapshot(data: Supplies(products: [])) => const EmptyView(
          icon: Icons.inventory_2_outlined,
          message: 'Ningún producto está marcado como de uso interno.',
        ),
        AsyncSnapshot(:final data?) => _form(StockItem.of(data.products)),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );

  Widget _form(List<StockItem> items) => PageBody(
    spacing: 12,
    children: [
      StockItemSearch(
        items: items,
        enabled: !_busy,
        onPicked: _quantity,
        onMissing: (code) => showMessage(context, 'Ningún producto de uso interno tiene el código $code.'),
      ),
      if (_lines.isEmpty) const Text('Agrega lo que necesitas.'),
      for (final MapEntry(:key, :value) in _lines.entries)
        Card(
          margin: EdgeInsets.zero,
          child: ListTile(
            title: Text(value.item.name),
            subtitle: Text('Pides ${value.quantity} · hay ${value.item.variant.stockStore} en la tienda'),
            onTap: _busy ? null : () => _quantity(value.item),
            trailing: IconButton(
              tooltip: 'Quitar ${value.item.name}',
              icon: const Icon(Icons.close),
              onPressed: _busy ? null : () => setState(() => _lines.remove(key)),
            ),
          ),
        ),
      AppTextField(label: 'Nota', hint: 'Opcional', controller: _note, maxLength: 1000),
      if (_error case final error?) MessageBanner(error),
      AppButton(label: 'Enviar pedido', loading: _busy, onPressed: _lines.isEmpty ? null : _send),
      const SizedBox(height: 32),
    ],
  );
}
