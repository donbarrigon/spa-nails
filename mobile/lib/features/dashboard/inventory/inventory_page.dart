import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/deps.dart';
import '../../../core/format.dart';
import '../products/product_widgets.dart';
import '../widgets/barcode_scanner.dart';
import '../widgets/dashboard_views.dart';

/// Lo que hay de cada producto en la tienda y en el spa.
class InventoryPage extends StatefulWidget {
  const InventoryPage({super.key});

  @override
  State<InventoryPage> createState() => _InventoryPageState();
}

class _InventoryPageState extends State<InventoryPage> {
  late Future<List<StockItem>> _items = _load();
  final _query = TextEditingController();
  var _onlyLow = false;

  Future<List<StockItem>> _load() async => StockItem.of(await AppDeps.of(context).storeAdminApi.products());

  void _reload() => setState(() {
    _items = _load();
  });

  @override
  void dispose() {
    _query.dispose();
    super.dispose();
  }

  Future<void> _open(StockItem item) async {
    await Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => StockItemPage(item: item)));
    if (mounted) _reload();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Inventario', showMenu: true),
    body: FutureBuilder(
      future: _items,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
        AsyncSnapshot(data: []) => const EmptyView(
          icon: Icons.inventory_2_outlined,
          message: 'Crea los productos para llevar su inventario.',
        ),
        AsyncSnapshot(:final data?) => _list(data),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );

  Widget _list(List<StockItem> all) {
    final low = all.where((item) => item.variant.low).length;
    final shown = [
      for (final item in all)
        if ((!_onlyLow || item.variant.low) && item.matches(_query.text)) item,
    ];
    return PageBody(
      spacing: 8,
      children: [
        AppTextField(
          label: 'Buscar',
          hint: 'Nombre, marca o código',
          controller: _query,
          suffix: ScanButton(
            onScanned: (code) {
              final item = StockItem.byBarcode(all, code);
              item == null ? showMessage(context, 'Ningún producto tiene el código $code.') : _open(item);
            },
          ),
          onChanged: (_) => setState(() {}),
        ),
        Align(
          alignment: Alignment.centerLeft,
          child: FilterChip(
            label: Text('Por acabarse ($low)'),
            selected: _onlyLow,
            onSelected: (on) => setState(() => _onlyLow = on),
          ),
        ),
        if (shown.isEmpty)
          EmptyView(
            icon: Icons.search_off,
            message: _onlyLow ? 'No hay productos por acabarse.' : 'Ningún producto coincide.',
          )
        else
          for (final item in shown)
            Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                leading: ProductThumb(url: item.product.images.firstOrNull?.url ?? ''),
                title: Text(item.name),
                subtitle: Text('Tienda: ${item.variant.stockStore} · Spa: ${item.variant.stockSpa}'),
                trailing: item.variant.low ? const StatusChip(label: 'Por acabarse', tone: StatusTone.warning) : null,
                onTap: () => _open(item),
              ),
            ),
      ],
    );
  }
}

/// Las existencias de una variante: sus costos, mínimos y movimientos, y
/// ajustarlas a mano.
class StockItemPage extends StatefulWidget {
  const StockItemPage({super.key, required this.item});

  final StockItem item;

  @override
  State<StockItemPage> createState() => _StockItemPageState();
}

class _StockItemPageState extends State<StockItemPage> {
  late var _variant = widget.item.variant;
  late Future<List<StockMovement>> _movements = _load();

  Future<List<StockMovement>> _load() => AppDeps.of(context).storeAdminApi.movements(_variant.id!);

  void _reload() => setState(() {
    _movements = _load();
  });

  Future<void> _dialog(Widget dialog) async {
    final saved = await showDialog<ProductVariant>(context: context, builder: (_) => dialog);
    if (saved == null || !mounted) return;
    setState(() => _variant = saved);
    _reload();
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    String minimum(int value) => value == 0 ? '' : ' (mínimo $value)';
    return Scaffold(
      appBar: AppTopBar(title: widget.item.name),
      body: PageBody(
        spacing: 12,
        children: [
          Text('Tienda: ${_variant.stockStore}${minimum(_variant.minStore)}', style: text.titleMedium),
          Text('Spa: ${_variant.stockSpa}${minimum(_variant.minSpa)}', style: text.titleMedium),
          if (_variant.lastCost > 0)
            Text(
              'Costo promedio ${formatMoney(_variant.averageCost)} · última compra ${formatMoney(_variant.lastCost)}',
            ),
          if (userCan(context, 'stock_movements.create'))
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                AppButton.outlined(
                  label: 'Ajustar existencias',
                  icon: Icons.tune,
                  expand: false,
                  onPressed: () => _dialog(_AdjustDialog(variant: _variant)),
                ),
                AppButton.text(
                  label: 'Cambiar mínimos',
                  onPressed: () => _dialog(_MinimumsDialog(variant: _variant)),
                ),
              ],
            ),
          const Divider(),
          Text('Movimientos', style: text.titleMedium),
          FutureBuilder(
            future: _movements,
            builder: (context, snapshot) => switch (snapshot) {
              AsyncSnapshot(hasError: true, :final error) => FailureView(
                message: errorMessage(error!),
                onRetry: _reload,
              ),
              AsyncSnapshot(data: []) => const Text('Todavía no hay movimientos.'),
              AsyncSnapshot(:final data?) => Column(
                children: [
                  for (final m in data)
                    ListTile(
                      contentPadding: EdgeInsets.zero,
                      title: Text('${m.kind.label} · ${m.location.label}'),
                      subtitle: Text(
                        [
                          formatDate(m.createdAt),
                          if (m.createdByName.isNotEmpty) m.createdByName,
                          if (m.reason.isNotEmpty) m.reason,
                        ].join(' · '),
                      ),
                      trailing: Text(
                        '${m.quantity > 0 ? '+' : ''}${m.quantity}\nquedan ${m.balance}',
                        textAlign: TextAlign.end,
                      ),
                    ),
                ],
              ),
              _ => const LinearProgressIndicator(),
            },
          ),
        ],
      ),
    );
  }
}

final _digits = [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(6)];

class _AdjustDialog extends StatefulWidget {
  const _AdjustDialog({required this.variant});

  final ProductVariant variant;

  @override
  State<_AdjustDialog> createState() => _AdjustDialogState();
}

class _AdjustDialogState extends State<_AdjustDialog> {
  final _quantity = TextEditingController();
  final _reason = TextEditingController();
  var _location = StockLocation.store;
  var _kind = StockKind.count;
  Map<String, String> _fields = const {};
  String? _error;
  var _busy = false;

  @override
  void dispose() {
    _quantity.dispose();
    _reason.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final quantity = int.tryParse(_quantity.text);
    if (quantity == null) return setState(() => _fields = const {'quantity': 'Escribe la cantidad.'});
    setState(() => _busy = true);
    try {
      final saved = await AppDeps.of(context).storeAdminApi
          .adjustStock(widget.variant.id!, location: _location, kind: _kind, quantity: quantity, reason: _reason.text);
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
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Ajustar existencias'),
    content: SingleChildScrollView(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          SegmentedButton(
            segments: [
              for (final l in StockLocation.values)
                ButtonSegment(
                  value: l,
                  label: Text(
                    '${l.label}: ${l == StockLocation.store ? widget.variant.stockStore : widget.variant.stockSpa}',
                  ),
                ),
            ],
            selected: {_location},
            onSelectionChanged: (s) => setState(() => _location = s.single),
          ),
          DropdownButtonFormField<StockKind>(
            initialValue: _kind,
            decoration: InputDecoration(labelText: 'Motivo', errorText: _fields['kind']),
            items: [for (final k in StockKind.manual) DropdownMenuItem(value: k, child: Text(k.label))],
            onChanged: (k) => setState(() => _kind = k ?? _kind),
          ),
          AppTextField(
            label: _kind == StockKind.count ? '¿Cuántos hay?' : '¿Cuántos salen?',
            controller: _quantity,
            keyboardType: TextInputType.number,
            inputFormatters: _digits,
            error: _fields['quantity'],
          ),
          AppTextField(label: 'Explicación', controller: _reason, maxLength: 300, error: _fields['reason']),
          if (_error case final error?) MessageBanner(error),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Guardar', expand: false, loading: _busy, onPressed: _save),
    ],
  );
}

class _MinimumsDialog extends StatefulWidget {
  const _MinimumsDialog({required this.variant});

  final ProductVariant variant;

  @override
  State<_MinimumsDialog> createState() => _MinimumsDialogState();
}

class _MinimumsDialogState extends State<_MinimumsDialog> {
  late final _store = TextEditingController(text: '${widget.variant.minStore}');
  late final _spa = TextEditingController(text: '${widget.variant.minSpa}');
  String? _error;
  var _busy = false;

  @override
  void dispose() {
    _store.dispose();
    _spa.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => _busy = true);
    try {
      final saved = await AppDeps.of(context).storeAdminApi
          .saveMinimums(widget.variant.id!, store: int.tryParse(_store.text) ?? 0, spa: int.tryParse(_spa.text) ?? 0);
      if (mounted) Navigator.of(context).pop(saved);
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error = ApiErrors.of(e);
      });
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Existencias mínimas'),
    content: SingleChildScrollView(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          const Text('Con esta cantidad o menos sale como por acabarse. 0 es sin aviso.'),
          for (final (label, controller) in [('En la tienda', _store), ('En el spa', _spa)])
            AppTextField(
              label: label,
              controller: controller,
              keyboardType: TextInputType.number,
              inputFormatters: _digits,
            ),
          if (_error case final error?) MessageBanner(error),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Guardar', expand: false, loading: _busy, onPressed: _save),
    ],
  );
}
