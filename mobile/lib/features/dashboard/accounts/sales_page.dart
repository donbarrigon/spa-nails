import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../../accounts/account_widgets.dart';
import '../widgets/dashboard_views.dart';
import 'accounts_page.dart';
import 'sale_widgets.dart';

/// Vender en el local: una venta nueva (cuenta sin cita) y las que quedaron
/// por cobrar. El encargado ve las de todos; el resto, las suyas.
class SalesPage extends StatefulWidget {
  const SalesPage({super.key});

  @override
  State<SalesPage> createState() => _SalesPageState();
}

class _SalesPageState extends State<SalesPage> {
  late Future<List<Account>> _sales = _load();
  var _busy = false;

  Future<List<Account>> _load() =>
      AppDeps.of(context).billingAdminApi.accounts(status: AccountStatus.pending, sales: true);

  void _reload() => setState(() {
    _sales = _load();
  });

  Future<void> _open(Account account) async {
    await StaffAccountPage.open(context, account.id, account: account);
    if (mounted) _reload();
  }

  Future<void> _start() async {
    final customer = await askSaleCustomer(context);
    if (customer == null || !mounted) return;
    setState(() => _busy = true);
    try {
      final sale = await AppDeps.of(context).billingAdminApi
          .openSale(userId: customer.userId, customerName: customer.name);
      if (mounted) await _open(sale);
    } on Object catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Vender', showMenu: true),
    body: RefreshIndicator(
      onRefresh: () async => _reload(),
      child: PageBody(
        spacing: 12,
        children: [
          AppButton(label: 'Nueva venta', icon: Icons.add_shopping_cart, loading: _busy, onPressed: _start),
          Text('Por cobrar', style: Theme.of(context).textTheme.titleMedium),
          FutureBuilder(
            future: _sales,
            builder: (context, snapshot) => switch (snapshot) {
              AsyncSnapshot(hasError: true, :final error) => FailureView(
                message: errorMessage(error!),
                onRetry: _reload,
              ),
              AsyncSnapshot(data: []) => const EmptyView(
                icon: Icons.point_of_sale_outlined,
                message: 'No hay ventas por cobrar.',
              ),
              AsyncSnapshot(:final data?) => Column(
                spacing: 8,
                children: [
                  for (final sale in data)
                    Card(
                      margin: EdgeInsets.zero,
                      child: ListTile(
                        title: Text(sale.customerName),
                        subtitle: Text('${formatLongDay(sale.createdAt)} · ${formatMoney(sale.total)}'),
                        trailing: AccountStatusChip(sale.status),
                        onTap: () => _open(sale),
                      ),
                    ),
                ],
              ),
              _ => const Center(child: CircularProgressIndicator()),
            },
          ),
          const SizedBox(height: 64),
        ],
      ),
    ),
  );
}
