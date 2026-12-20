import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/message_banner.dart';
import '../../../core/deps.dart';
import '../promotions/promotion_fields.dart' show DateButton;
import '../widgets/dashboard_views.dart';
import 'supplier_field.dart';

/// Los datos de la factura: abre un ingreso, o cambia los de [purchase].
/// Responde la compra guardada.
class InvoiceDialog extends StatefulWidget {
  const InvoiceDialog({super.key, this.purchase});

  final Purchase? purchase;

  @override
  State<InvoiceDialog> createState() => _InvoiceDialogState();
}

class _InvoiceDialogState extends State<InvoiceDialog> {
  late String? _supplier = widget.purchase?.supplierId;
  late String? _order = widget.purchase?.purchaseOrderId;
  late final _number = TextEditingController(text: widget.purchase?.invoiceNumber);
  late final _total = TextEditingController(text: widget.purchase?.invoiceTotal?.toString());
  late final _note = TextEditingController(text: widget.purchase?.note);
  late DateTime? _date = DateTime.tryParse(widget.purchase?.invoiceDate ?? '');
  var _orders = const <PurchaseOrder>[];
  Map<String, String> _fields = const {};
  String? _error;
  var _busy = false;

  @override
  void initState() {
    super.initState();
    if (userCan(context, 'purchase_orders.viewAny')) _loadOrders();
  }

  // Sin las órdenes se puede ingresar igual: la orden es opcional.
  Future<void> _loadOrders() async {
    try {
      final orders = await AppDeps.of(context).storeAdminApi.purchaseOrders();
      if (mounted) setState(() => _orders = orders);
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = 'No se pudieron cargar las órdenes. ${ApiErrors.of(e)}');
    }
  }

  @override
  void dispose() {
    _number.dispose();
    _total.dispose();
    _note.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final supplier = _supplier;
    if (supplier == null) return setState(() => _fields = const {'supplier_id': 'Elige el proveedor.'});
    setState(() => _busy = true);
    try {
      final saved = await AppDeps.of(context).storeAdminApi.savePurchase(
        Purchase(
          supplierId: supplier,
          purchaseOrderId: _order,
          invoiceNumber: _number.text.trim(),
          invoiceDate: _date?.toIso8601String().substring(0, 10),
          invoiceTotal: int.tryParse(_total.text),
          note: _note.text.trim(),
        ),
        id: widget.purchase?.id,
      );
      if (mounted) Navigator.of(context).pop(saved);
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _fields = e.fields;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : null;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final orders = [
      for (final order in _orders)
        if (order.supplierId == _supplier && (order.pending || order.id == _order)) order,
    ];
    return AlertDialog(
      title: Text(widget.purchase == null ? 'Ingresar una factura' : 'Datos de la factura'),
      content: SizedBox(
        width: 420,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            spacing: 12,
            children: [
              SupplierField(
                value: _supplier,
                error: _fields['supplier_id'],
                onChanged: (id) => setState(() {
                  if (id != _supplier) _order = null;
                  _supplier = id;
                }),
              ),
              if (orders.isNotEmpty)
                DropdownButtonFormField<String?>(
                  key: ValueKey(_supplier),
                  isExpanded: true,
                  initialValue: _order,
                  decoration: InputDecoration(labelText: 'Orden de compra', errorText: _fields['purchase_order_id']),
                  items: [
                    const DropdownMenuItem(child: Text('Sin orden')),
                    for (final order in orders)
                      DropdownMenuItem(
                        value: order.id,
                        child: Text('Orden ${order.id} · ${order.lines.length} productos'),
                      ),
                  ],
                  onChanged: (id) => setState(() => _order = id),
                ),
              AppTextField(
                label: 'Número de factura',
                controller: _number,
                maxLength: 40,
                error: _fields['invoice_number'],
              ),
              DateButton(
                label: 'Fecha de la factura',
                value: _date,
                clearable: true,
                onChanged: (d) => setState(() => _date = d),
              ),
              AppTextField(
                label: 'Total de la factura',
                hint: 'Opcional, para comparar al terminar',
                controller: _total,
                keyboardType: TextInputType.number,
                inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(10)],
                error: _fields['invoice_total'],
              ),
              AppTextField(label: 'Nota', hint: 'Opcional', controller: _note, maxLength: 1000, error: _fields['note']),
              if (_error case final error?) MessageBanner(error),
            ],
          ),
        ),
      ),
      actions: [
        AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
        AppButton(
          label: widget.purchase == null ? 'Empezar' : 'Guardar',
          expand: false,
          loading: _busy,
          onPressed: _save,
        ),
      ],
    );
  }
}
