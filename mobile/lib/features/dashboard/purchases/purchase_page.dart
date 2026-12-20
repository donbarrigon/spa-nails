import 'dart:io';

import 'package:client/client.dart';
import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:image_picker/image_picker.dart';
import 'package:open_filex/open_filex.dart';
import 'package:path_provider/path_provider.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../products/product_editor_page.dart';
import '../widgets/dashboard_views.dart';
import '../widgets/stock_item_search.dart';
import 'invoice_dialog.dart';

/// El ingreso de una factura: cada producto se guarda al agregarlo, y al
/// terminar entran las existencias. Cerrada, solo se ve.
class PurchasePage extends StatefulWidget {
  const PurchasePage({super.key, required this.purchase});

  final Purchase purchase;

  @override
  State<PurchasePage> createState() => _PurchasePageState();
}

class _PurchasePageState extends State<PurchasePage> {
  late var _purchase = widget.purchase;
  var _products = const <Product>[];
  PurchaseOrder? _order;
  String? _error;
  var _busy = false;

  StoreAdminApi get _api => AppDeps.of(context).storeAdminApi;

  /// Solo lo edita quien lo tiene abierto.
  bool get _editable => _purchase.open && _purchase.holderId == currentUser(context)?.id;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    if (!_editable) return;
    try {
      final products = await _api.products();
      if (!mounted) return;
      setState(() => _products = products);
      await _loadOrder();
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = ApiErrors.of(e));
    }
  }

  Future<void> _loadOrder() async {
    final id = _purchase.purchaseOrderId;
    if (id == null || !userCan(context, 'purchase_orders.viewAny')) return setState(() => _order = null);
    final orders = await _api.purchaseOrders();
    if (mounted) setState(() => _order = orders.where((o) => o.id == id).firstOrNull);
  }

  Future<bool> _run(Future<Purchase> Function() action, {String? done}) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final saved = await action();
      if (!mounted) return false;
      setState(() => _purchase = saved);
      if (done != null) showMessage(context, done);
      return true;
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.fields.values.firstOrNull ?? ApiErrors.of(e));
      return false;
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _add(StockItem item, {int quantity = 1}) async {
    final line = _purchase.lines.where((l) => l.variantId == item.variant.id && l.quantity > 0).firstOrNull;
    final entry = await showDialog<(int, int)>(
      context: context,
      builder: (_) => _LineDialog(
        title: item.name,
        quantity: quantity,
        cost: line?.unitCost ?? item.variant.lastCost,
        already: line?.quantity ?? 0,
      ),
    );
    if (entry == null || !mounted) return;
    await _run(() => _api.addPurchaseLine(_purchase.id, item.variant.id!, entry.$1, entry.$2));
  }

  Future<void> _missing(String code) async {
    if (!userCan(context, 'products.create')) {
      return showMessage(context, 'Ningún producto tiene el código $code.');
    }
    if (!await confirm(
      context,
      title: 'Producto nuevo',
      message: 'Ningún producto tiene el código $code. ¿Lo creas ahora? Tu ingreso queda guardado.',
      action: 'Crear producto',
    )) {
      return;
    }
    await _createProduct(code);
  }

  Future<void> _createProduct([String code = '']) async {
    if (!mounted) return;
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ProductEditorPage(products: _products, barcode: code),
      ),
    );
    if (!mounted) return;
    try {
      final products = await _api.products();
      if (!mounted) return;
      setState(() => _products = products);
      final item = StockItem.byBarcode(StockItem.of(products), code);
      if (item != null) await _add(item);
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = ApiErrors.of(e));
    }
  }

  Future<void> _editLine(PurchaseLine line) async {
    final entry = await showDialog<(int, int)>(
      context: context,
      builder: (_) => _LineDialog(title: line.description, quantity: line.quantity, cost: line.unitCost),
    );
    if (entry == null || !mounted) return;
    await _run(() => _api.setPurchaseLine(line.id, entry.$1, entry.$2));
  }

  Future<void> _editInvoice() async {
    final saved = await showDialog<Purchase>(
      context: context,
      builder: (_) => InvoiceDialog(purchase: _purchase),
    );
    if (saved == null || !mounted) return;
    setState(() => _purchase = saved);
    try {
      await _loadOrder();
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = ApiErrors.of(e));
    }
  }

  Future<void> _attach() async {
    final choice = await showModalBottomSheet<String>(
      context: context,
      showDragHandle: true,
      builder: (context) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (ImagePicker().supportsImageSource(ImageSource.camera))
              ListTile(
                leading: const Icon(Icons.photo_camera_outlined),
                title: const Text('Tomar foto'),
                onTap: () => Navigator.pop(context, 'camera'),
              ),
            ListTile(
              leading: const Icon(Icons.attach_file),
              title: const Text('Elegir foto o PDF'),
              onTap: () => Navigator.pop(context, 'file'),
            ),
          ],
        ),
      ),
    );
    if (choice == null || !mounted) return;
    final Uint8List bytes;
    final String name;
    if (choice == 'camera') {
      final photo = await ImagePicker().pickImage(
        source: ImageSource.camera,
        maxWidth: 2500,
        maxHeight: 2500,
        imageQuality: 85,
      );
      if (photo == null) return;
      (bytes, name) = (await photo.readAsBytes(), photo.name);
    } else {
      final files = await FilePicker.pickFiles(
        type: FileType.custom,
        allowedExtensions: const ['pdf', 'jpg', 'jpeg', 'png', 'webp'],
      );
      if (files.isEmpty) return;
      (bytes, name) = (await files.first.readAsBytes(), files.first.name);
    }
    if (mounted) await _run(() => _api.uploadPurchaseFile(_purchase.id, bytes, name), done: 'Guardamos la factura.');
  }

  Future<void> _openFile() async {
    try {
      final bytes = await AppDeps.of(context).api.download(_purchase.fileUrl);
      final dir = await getTemporaryDirectory();
      final file = File('${dir.path}/compra-${_purchase.id}-${_purchase.fileName}');
      await file.writeAsBytes(bytes);
      final result = await OpenFilex.open(file.path);
      if (result.type != ResultType.done && mounted) {
        showMessage(context, 'No hay una app para abrir este archivo. Quedó en ${file.path}');
      }
    } on ApiException catch (e) {
      if (mounted) showMessage(context, ApiErrors.of(e));
    }
  }

  Future<void> _close() async {
    final warnings = [
      ..._purchase.warnings(formatMoney),
      if (_purchase.fileUrl.isEmpty) 'No tiene la foto o el PDF de la factura.',
    ];
    if (!await confirm(
      context,
      title: warnings.isEmpty ? 'Terminar ingreso' : 'Revisa antes de terminar',
      message: [
        ...warnings,
        'Al terminar, las existencias entran a la tienda y solo un administrador puede reabrirlo.',
      ].join('\n\n'),
      action: 'Terminar',
    )) {
      return;
    }
    if (mounted) await _run(() => _api.closePurchase(_purchase.id, closed: true), done: 'Entró al inventario.');
  }

  Future<void> _discard() async {
    if (!await confirm(
      context,
      title: 'Descartar ingreso',
      message: 'Va a la papelera con los productos que agregaste.',
      action: 'Descartar',
    )) {
      return;
    }
    if (!mounted) return;
    try {
      await _api.discardPurchase(_purchase.id);
      if (mounted) Navigator.of(context).pop();
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = ApiErrors.of(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final purchase = _purchase;
    final editable = _editable;
    final items = StockItem.of(_products);
    final admin = currentUser(context)?.roles.contains('admin') ?? false;
    final pending = [
      for (final line in _order?.lines ?? const <OrderLine>[])
        if (line.missing > 0 && !purchase.lines.any((l) => l.variantId == line.variantId)) line,
    ];
    return Scaffold(
      appBar: AppTopBar(
        title: '${purchase.supplierName} · ${purchase.invoiceNumber}',
        actions: [
          if (editable)
            IconButton(
              tooltip: 'Datos de la factura',
              icon: const Icon(Icons.edit_outlined),
              onPressed: _busy ? null : _editInvoice,
            ),
        ],
      ),
      body: PageBody(
        spacing: 12,
        children: [
          if (purchase.open && !editable) ...[
            Text('Lo está ingresando ${purchase.holderName}.'),
            if (userCan(context, 'purchases.update'))
              AppButton.outlined(
                label: 'Continuarlo yo',
                onPressed: _busy
                    ? null
                    : () async {
                        if (await _run(() => _api.takePurchase(purchase.id)) && mounted) await _load();
                      },
              ),
          ],
          if (purchase.invoiceDate case final date?)
            Text('Factura del ${formatLongDay(DateTime.parse(date), utc: false)}'),
          if (purchase.note.isNotEmpty) Text(purchase.note),
          Wrap(
            spacing: 8,
            children: [
              if (purchase.fileUrl.isNotEmpty)
                AppButton.text(label: 'Ver factura', icon: Icons.description_outlined, onPressed: _openFile),
              if (editable)
                AppButton.text(
                  label: purchase.fileUrl.isEmpty ? 'Adjuntar factura' : 'Cambiar factura',
                  icon: Icons.attach_file,
                  onPressed: _busy ? null : _attach,
                ),
            ],
          ),
          if (editable) ...[
            StockItemSearch(items: items, enabled: !_busy, onPicked: _add, onMissing: _missing),
            if (userCan(context, 'products.create'))
              Align(
                alignment: Alignment.centerLeft,
                child: AppButton.text(label: 'Crear un producto', onPressed: _busy ? null : _createProduct),
              ),
          ],
          if (_error case final error?) MessageBanner(error),
          if (editable && pending.isNotEmpty) ...[
            Text('Falta de la orden', style: text.titleMedium),
            for (final line in pending)
              ListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(line.description),
                subtitle: Text('Faltan ${line.missing}'),
                trailing: const Icon(Icons.add),
                onTap: _busy
                    ? null
                    : () {
                        final item = items.where((i) => i.variant.id == line.variantId).firstOrNull;
                        item == null
                            ? showMessage(context, 'Este producto ya no existe.')
                            : _add(item, quantity: line.missing);
                      },
              ),
          ],
          Text('Productos', style: text.titleMedium),
          if (purchase.lines.isEmpty) const Text('Todavía no has agregado productos.'),
          for (final line in purchase.lines)
            Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                title: Text(line.description),
                subtitle: Text(
                  line.quantity == 0
                      ? 'Se quita del inventario al terminar'
                      : '${line.quantity} × ${formatMoney(line.unitCost)} = ${formatMoney(line.quantity * line.unitCost)}'
                            '${line.costJumped ? '\nAntes costó ${formatMoney(line.lastCost)}' : ''}',
                ),
                onTap: editable && !_busy ? () => _editLine(line) : null,
                trailing: editable && line.quantity > 0
                    ? IconButton(
                        tooltip: 'Quitar ${line.description}',
                        icon: const Icon(Icons.close),
                        onPressed: _busy ? null : () => _run(() => _api.removePurchaseLine(line.id)),
                      )
                    : null,
              ),
            ),
          Text('Total: ${formatMoney(purchase.total)}', style: text.titleLarge),
          if (editable)
            AppButton(
              label: 'Terminar ingreso',
              icon: Icons.check,
              onPressed: _busy || purchase.total == 0 && purchase.lines.isEmpty ? null : _close,
            ),
          if (purchase.open && purchase.receivedAt == null && (editable || userCan(context, 'purchases.update')))
            AppButton.text(label: 'Descartar ingreso', onPressed: _busy ? null : _discard),
          if (!purchase.open && admin)
            AppButton.outlined(
              label: 'Reabrir para corregir',
              onPressed: _busy
                  ? null
                  : () async {
                      if (await _run(() => _api.closePurchase(purchase.id, closed: false)) && mounted) await _load();
                    },
            ),
          const SizedBox(height: 32),
        ],
      ),
    );
  }
}

/// Cantidad y costo de un producto; responde los dos. El costo llega con el
/// de la última compra.
class _LineDialog extends StatefulWidget {
  const _LineDialog({required this.title, required this.quantity, required this.cost, this.already = 0});

  final String title;
  final int quantity;
  final int cost;

  /// Los que ya están en la compra: se suman.
  final int already;

  @override
  State<_LineDialog> createState() => _LineDialogState();
}

class _LineDialogState extends State<_LineDialog> {
  late final _quantity = TextEditingController(text: '${widget.quantity == 0 ? 1 : widget.quantity}')
    ..selection = TextSelection(baseOffset: 0, extentOffset: '${widget.quantity == 0 ? 1 : widget.quantity}'.length);
  late final _cost = TextEditingController(text: widget.cost == 0 ? '' : '${widget.cost}');
  String? _quantityError;
  String? _costError;

  @override
  void dispose() {
    _quantity.dispose();
    _cost.dispose();
    super.dispose();
  }

  void _save() {
    final quantity = int.tryParse(_quantity.text) ?? 0;
    final cost = int.tryParse(_cost.text);
    if (quantity > 0 && cost != null) return Navigator.of(context).pop((quantity, cost));
    setState(() {
      _quantityError = quantity > 0 ? null : 'Escribe la cantidad.';
      _costError = cost == null ? 'Escribe el costo.' : null;
    });
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.title),
    content: SingleChildScrollView(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          if (widget.already > 0) Text('Ya hay ${widget.already} en esta compra: se suman.'),
          AppTextField(
            label: 'Cantidad',
            controller: _quantity,
            autofocus: true,
            keyboardType: TextInputType.number,
            textInputAction: TextInputAction.next,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(5)],
            error: _quantityError,
          ),
          AppTextField(
            label: 'Costo de cada uno (pesos)',
            controller: _cost,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(8)],
            error: _costError,
            onSubmitted: (_) => _save(),
          ),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Guardar', expand: false, onPressed: _save),
    ],
  );
}
