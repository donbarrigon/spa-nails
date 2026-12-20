import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../products/product_widgets.dart';
import '../widgets/barcode_scanner.dart';
import '../widgets/dashboard_views.dart';

/// Empezar un envase de lo que hay sin abrir en el spa. [open] son los que
/// ya están abiertos: siguen contando en las existencias.
class OpenContainerPage extends StatefulWidget {
  const OpenContainerPage({super.key, required this.open});

  final List<SupplyContainer> open;

  @override
  State<OpenContainerPage> createState() => _OpenContainerPageState();
}

class _OpenContainerPageState extends State<OpenContainerPage> {
  late Future<Supplies> _supplies = _load();
  final _query = TextEditingController();

  Future<Supplies> _load() => AppDeps.of(context).storeAdminApi.supplies();

  @override
  void dispose() {
    _query.dispose();
    super.dispose();
  }

  int _unopened(StockItem item) =>
      item.variant.stockSpa - widget.open.where((c) => c.variantId == item.variant.id).length;

  Future<void> _start(StockItem item, Supplies supplies) async {
    final opened = await showDialog<bool>(
      context: context,
      builder: (_) => _UserDialog(item: item, staff: supplies.staff),
    );
    if (opened != true || !mounted) return;
    showMessage(context, 'Empezamos el envase.');
    Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Empezar un envase'),
    body: FutureBuilder(
      future: _supplies,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(
          message: errorMessage(error!),
          onRetry: () => setState(() {
            _supplies = _load();
          }),
        ),
        AsyncSnapshot(:final data?) => _list(data),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );

  Widget _list(Supplies supplies) {
    final items = [
      for (final item in StockItem.of(supplies.products))
        if (_unopened(item) > 0) item,
    ];
    if (items.isEmpty) {
      return const EmptyView(
        icon: Icons.inventory_2_outlined,
        message: 'En el spa no queda nada sin abrir. Haz un pedido interno.',
      );
    }
    final shown = [
      for (final item in items)
        if (item.matches(_query.text)) item,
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
              final item = StockItem.byBarcode(items, code);
              item == null
                  ? showMessage(context, 'En el spa no hay sin abrir con el código $code.')
                  : _start(item, supplies);
            },
          ),
          onChanged: (_) => setState(() {}),
        ),
        if (shown.isEmpty) const EmptyView(icon: Icons.search_off, message: 'Ningún producto coincide.'),
        for (final item in shown)
          Card(
            margin: EdgeInsets.zero,
            child: ListTile(
              leading: ProductThumb(url: item.product.images.firstOrNull?.url ?? ''),
              title: Text(item.name),
              subtitle: Text('${_unopened(item)} sin abrir'),
              onTap: () => _start(item, supplies),
            ),
          ),
      ],
    );
  }
}

/// Quién va a usar el envase. Responde `true` si se abrió.
class _UserDialog extends StatefulWidget {
  const _UserDialog({required this.item, required this.staff});

  final StockItem item;
  final List<({String id, String name})> staff;

  @override
  State<_UserDialog> createState() => _UserDialogState();
}

class _UserDialogState extends State<_UserDialog> {
  String? _user;
  String? _error;
  var _busy = false;

  Future<void> _save() async {
    setState(() => _busy = true);
    try {
      await AppDeps.of(context).storeAdminApi.openContainer(widget.item.variant.id!, userId: _user);
      if (mounted) Navigator.of(context).pop(true);
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : e.fields.values.first;
      });
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.item.name),
    content: Column(
      mainAxisSize: MainAxisSize.min,
      spacing: 12,
      children: [
        DropdownButtonFormField<String?>(
          initialValue: _user,
          isExpanded: true,
          decoration: const InputDecoration(labelText: '¿Quién lo usa?'),
          items: [
            const DropdownMenuItem(child: Text('Todo el spa')),
            for (final person in widget.staff) DropdownMenuItem(value: person.id, child: Text(person.name)),
          ],
          onChanged: (id) => setState(() => _user = id),
        ),
        if (_error case final error?) MessageBanner(error),
      ],
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Empezar', expand: false, loading: _busy, onPressed: _save),
    ],
  );
}
