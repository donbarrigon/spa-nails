import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/deps.dart';
import '../../../core/format.dart';
import '../widgets/dashboard_views.dart';
import 'invoice_dialog.dart';
import 'order_editor_page.dart';
import 'purchase_page.dart';

/// Las facturas de compra que se ingresan y las órdenes a los proveedores.
class PurchasesPage extends StatefulWidget {
  const PurchasesPage({super.key});

  @override
  State<PurchasesPage> createState() => _PurchasesPageState();
}

class _PurchasesPageState extends State<PurchasesPage> {
  late Future<List<Purchase>> _purchases = _loadPurchases();
  late Future<List<PurchaseOrder>> _orders = _loadOrders();

  Future<List<Purchase>> _loadPurchases() => AppDeps.of(context).storeAdminApi.purchases();

  Future<List<PurchaseOrder>> _loadOrders() async => userCan(context, 'purchase_orders.viewAny')
      ? AppDeps.of(context).storeAdminApi.purchaseOrders()
      : const <PurchaseOrder>[];

  void _reload() => setState(() {
    _purchases = _loadPurchases();
    _orders = _loadOrders();
  });

  Future<void> _open(Purchase purchase) async {
    await Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => PurchasePage(purchase: purchase)));
    if (mounted) _reload();
  }

  Future<void> _start() async {
    final purchase = await showDialog<Purchase>(context: context, builder: (_) => const InvoiceDialog());
    if (purchase != null && mounted) await _open(purchase);
  }

  Future<void> _editOrder([PurchaseOrder? order]) async {
    await Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => OrderEditorPage(order: order)));
    if (mounted) _reload();
  }

  @override
  Widget build(BuildContext context) => DefaultTabController(
    length: 2,
    child: Scaffold(
      appBar: const AppTopBar(
        title: 'Compras',
        showMenu: true,
        bottom: TabBar(
          tabs: [
            Tab(text: 'Ingresos'),
            Tab(text: 'Órdenes'),
          ],
        ),
      ),
      body: TabBarView(
        children: [
          FutureBuilder(
            future: _purchases,
            builder: (context, snapshot) => switch (snapshot) {
              AsyncSnapshot(hasError: true, :final error) => FailureView(
                message: errorMessage(error!),
                onRetry: _reload,
              ),
              AsyncSnapshot(:final data?) => _purchaseList(data),
              _ => const Center(child: CircularProgressIndicator()),
            },
          ),
          FutureBuilder(
            future: _orders,
            builder: (context, snapshot) => switch (snapshot) {
              AsyncSnapshot(hasError: true, :final error) => FailureView(
                message: errorMessage(error!),
                onRetry: _reload,
              ),
              AsyncSnapshot(:final data?) => _orderList(data),
              _ => const Center(child: CircularProgressIndicator()),
            },
          ),
        ],
      ),
    ),
  );

  Widget _purchaseList(List<Purchase> purchases) {
    final me = currentUser(context)?.id;
    final mine = purchases.where((p) => p.open && p.holderId == me).firstOrNull;
    return PageBody(
      spacing: 8,
      children: [
        // Uno abierto a la vez: se sigue el que hay, o se empieza otro.
        if (mine != null)
          AppButton(
            label: 'Continuar mi ingreso: ${mine.supplierName} ${mine.invoiceNumber}',
            icon: Icons.play_arrow,
            onPressed: () => _open(mine),
          )
        else if (userCan(context, 'purchases.create'))
          AppButton(label: 'Ingresar una factura', icon: Icons.add, onPressed: _start),
        if (purchases.isEmpty) const EmptyView(icon: Icons.receipt_outlined, message: 'Todavía no hay compras.'),
        for (final purchase in purchases)
          Card(
            margin: EdgeInsets.zero,
            child: ListTile(
              title: Text('${purchase.supplierName} · ${purchase.invoiceNumber}'),
              subtitle: Text(
                [
                  formatMoney(purchase.total),
                  if (purchase.receivedAt case final at?) formatDate(at),
                  if (purchase.open) purchase.holderName,
                ].join(' · '),
              ),
              trailing: purchase.open
                  ? const StatusChip(label: 'Abierto', tone: StatusTone.warning)
                  : const StatusChip(label: 'Ingresado', tone: StatusTone.success),
              onTap: () => _open(purchase),
            ),
          ),
      ],
    );
  }

  Widget _orderList(List<PurchaseOrder> orders) => PageBody(
    spacing: 8,
    children: [
      if (userCan(context, 'purchase_orders.create'))
        AppButton.outlined(label: 'Nueva orden de compra', icon: Icons.add, onPressed: _editOrder),
      if (orders.isEmpty)
        const EmptyView(icon: Icons.assignment_outlined, message: 'Todavía no hay órdenes de compra.'),
      for (final order in orders)
        Card(
          margin: EdgeInsets.zero,
          child: ListTile(
            title: Text('Orden ${order.id} · ${order.supplierName}'),
            subtitle: Text(
              [
                if (order.createdAt case final at?) formatDate(at),
                '${order.lines.length} ${order.lines.length == 1 ? 'producto' : 'productos'}',
              ].join(' · '),
            ),
            trailing: switch (order) {
              PurchaseOrder(complete: true) => const StatusChip(label: 'Completa', tone: StatusTone.success),
              PurchaseOrder(closedAt: _?) => const StatusChip(label: 'Cerrada', tone: StatusTone.neutral),
              _ when order.lines.any((l) => l.received > 0) => const StatusChip(
                label: 'Llegó una parte',
                tone: StatusTone.warning,
              ),
              _ => const StatusChip(label: 'Por llegar', tone: StatusTone.warning),
            },
            onTap: () => _editOrder(order),
          ),
        ),
    ],
  );
}
