import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import '../widgets/stock_item_search.dart';
import 'supplier_field.dart';

/// Una orden de compra: qué se le pide al proveedor y cuánto ha llegado.
class OrderEditorPage extends StatefulWidget {
  const OrderEditorPage({super.key, this.order});

  final PurchaseOrder? order;

  @override
  State<OrderEditorPage> createState() => _OrderEditorPageState();
}

class _OrderEditorPageState extends State<OrderEditorPage> {
  late PurchaseOrder? _saved = widget.order;
  late String? _supplier = _saved?.supplierId;
  late List<OrderLine> _lines = [...?_saved?.lines];
  late final _note = TextEditingController(text: _saved?.note);
  late final Future<List<Product>> _products = AppDeps.of(context).storeAdminApi.products();
  Map<String, String> _fields = const {};
  String? _error;
  var _busy = false;

  StoreAdminApi get _api => AppDeps.of(context).storeAdminApi;

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _run(Future<PurchaseOrder> Function() action, String done) async {
    setState(() {
      _busy = true;
      _error = null;
      _fields = const {};
    });
    try {
      final saved = await action();
      if (!mounted) return;
      setState(() {
        _saved = saved;
        _lines = [...saved.lines];
      });
      showMessage(context, done);
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _fields = e.fields;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : e.fields.values.first;
      });
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _save() async {
    final supplier = _supplier;
    if (supplier == null) return setState(() => _fields = const {'supplier_id': 'Elige el proveedor.'});
    await _run(
      () => _api.savePurchaseOrder(
        PurchaseOrder(supplierId: supplier, lines: _lines, note: _note.text.trim()),
        id: _saved?.id,
      ),
      'Guardamos la orden.',
    );
  }

  Future<void> _quantity(String variantId, String description, int quantity, {int received = 0}) async {
    final value = await showDialog<int>(
      context: context,
      builder: (_) => _QuantityDialog(title: description, quantity: quantity),
    );
    if (value == null || !mounted) return;
    final line = OrderLine(variantId: variantId, description: description, quantity: value, received: received);
    final index = _lines.indexWhere((l) => l.variantId == variantId);
    setState(() => index < 0 ? _lines.add(line) : _lines[index] = line);
  }

  Future<void> _delete() async {
    if (!await confirm(
      context,
      title: 'Mandar a la papelera',
      message: 'Las compras que ya llegaron se conservan.',
      action: 'Mandar',
    )) {
      return;
    }
    if (!mounted) return;
    try {
      await _api.deletePurchaseOrder(_saved!.id);
      if (mounted) Navigator.of(context).pop();
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = ApiErrors.of(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final saved = _saved;
    final canUpdate = userCan(context, 'purchase_orders.update');
    final editable = saved == null || (canUpdate && saved.closedAt == null);
    return Scaffold(
      appBar: AppTopBar(title: saved == null ? 'Nueva orden de compra' : 'Orden ${saved.id}'),
      body: PageBody(
        spacing: 12,
        children: [
          if (editable) ...[
            SupplierField(
              value: _supplier,
              error: _fields['supplier_id'],
              onChanged: (id) => setState(() => _supplier = id),
            ),
            FutureBuilder(
              future: _products,
              builder: (context, snapshot) => switch (snapshot) {
                AsyncSnapshot(hasError: true, :final error) => Text(errorMessage(error!)),
                AsyncSnapshot(:final data?) => StockItemSearch(
                  items: StockItem.of(data),
                  enabled: !_busy,
                  onPicked: (item) {
                    final line = _lines.where((l) => l.variantId == item.variant.id).firstOrNull;
                    _quantity(item.variant.id!, item.name, line?.quantity ?? 1, received: line?.received ?? 0);
                  },
                  onMissing: (code) => showMessage(context, 'Ningún producto tiene el código $code.'),
                ),
                _ => const LinearProgressIndicator(),
              },
            ),
          ] else
            Text(saved.supplierName, style: Theme.of(context).textTheme.titleMedium),
          if (_lines.isEmpty) const Text('Agrega lo que vas a pedir.'),
          for (final line in _lines)
            Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                title: Text(line.description),
                subtitle: Text('Se piden ${line.quantity}${saved == null ? '' : ' · han llegado ${line.received}'}'),
                onTap: editable && !_busy
                    ? () => _quantity(line.variantId, line.description, line.quantity, received: line.received)
                    : null,
                trailing: editable
                    ? IconButton(
                        tooltip: 'Quitar ${line.description}',
                        icon: const Icon(Icons.close),
                        onPressed: _busy ? null : () => setState(() => _lines.remove(line)),
                      )
                    : null,
              ),
            ),
          if (editable)
            AppTextField(label: 'Nota', hint: 'Opcional', controller: _note, maxLength: 1000, error: _fields['note'])
          else if (saved.note.isNotEmpty)
            Text(saved.note),
          if (_error case final error?) MessageBanner(error),
          if (editable) AppButton(label: 'Guardar', onPressed: _busy || _lines.isEmpty ? null : _save),
          if (saved != null && canUpdate && !saved.complete)
            AppButton.outlined(
              label: saved.closedAt == null ? 'Ya no esperar lo que falta' : 'Volver a abrir',
              onPressed: _busy
                  ? null
                  : () => _run(
                      () => _api.closePurchaseOrder(saved.id, closed: saved.closedAt == null),
                      saved.closedAt == null ? 'Cerramos la orden.' : 'La orden está abierta otra vez.',
                    ),
            ),
          if (saved != null && userCan(context, 'purchase_orders.delete'))
            AppButton.text(label: 'Mandar a la papelera', onPressed: _busy ? null : _delete),
          const SizedBox(height: 32),
        ],
      ),
    );
  }
}

class _QuantityDialog extends StatefulWidget {
  const _QuantityDialog({required this.title, required this.quantity});

  final String title;
  final int quantity;

  @override
  State<_QuantityDialog> createState() => _QuantityDialogState();
}

class _QuantityDialogState extends State<_QuantityDialog> {
  late final _quantity = TextEditingController(text: '${widget.quantity}')
    ..selection = TextSelection(baseOffset: 0, extentOffset: '${widget.quantity}'.length);

  @override
  void dispose() {
    _quantity.dispose();
    super.dispose();
  }

  void _save() {
    final quantity = int.tryParse(_quantity.text) ?? 0;
    if (quantity > 0) Navigator.of(context).pop(quantity);
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.title),
    content: AppTextField(
      label: 'Cantidad',
      controller: _quantity,
      autofocus: true,
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(5)],
      onSubmitted: (_) => _save(),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Guardar', expand: false, onPressed: _save),
    ],
  );
}
