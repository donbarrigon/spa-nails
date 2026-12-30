import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../components/app_button.dart';
import '../../components/app_text_field.dart';
import '../../components/app_top_bar.dart';
import '../../components/message_banner.dart';
import '../../components/page_body.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart';
import 'account_widgets.dart';

/// "Mis cuentas": el saldo a favor y las cuentas, las por pagar primero.
class MyAccountsPage extends StatefulWidget {
  const MyAccountsPage({super.key});

  @override
  State<MyAccountsPage> createState() => _MyAccountsPageState();
}

class _MyAccountsPageState extends State<MyAccountsPage> {
  late Future<(List<Account>, Balance)> _data = _load();

  Future<(List<Account>, Balance)> _load() async {
    final api = AppDeps.of(context).billingApi;
    return (await api.accounts(), await api.balance());
  }

  void _reload() => setState(() {
    _data = _load();
  });

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Mis cuentas', showMenu: true),
    body: FutureBuilder(
      future: _data,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
        AsyncSnapshot(data: (final accounts, final balance)) => RefreshIndicator(
          onRefresh: () async => _reload(),
          child: PageBody(
            spacing: 12,
            children: [
              if (balance.balance > 0)
                MessageBanner(
                  'Tienes ${formatMoney(balance.balance)} de saldo a favor. Úsalo para pagar tus cuentas.',
                  tone: MessageTone.info,
                ),
              if (accounts.isEmpty)
                const EmptyView(
                  icon: Icons.receipt_long_outlined,
                  message: 'Todavía no tienes cuentas. Se generan al terminar tu servicio o al comprar en el local.',
                ),
              for (final account in accounts)
                Card(
                  margin: EdgeInsets.zero,
                  child: ListTile(
                    title: Text(account.origin(formatLongDay)),
                    subtitle: Text(
                      'Total ${formatMoney(account.total)}'
                      '${account.isPayable ? ' · falta ${formatMoney(account.due)}' : ''}',
                    ),
                    trailing: AccountStatusChip(account.status),
                    onTap: () async {
                      await AccountDetailPage.open(context, account);
                      _reload();
                    },
                  ),
                ),
            ],
          ),
        ),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );
}

/// El detalle de una cuenta del cliente: líneas, pagos y cómo pagar (en
/// línea, con el saldo a favor) y el código de descuento.
class AccountDetailPage extends StatefulWidget {
  const AccountDetailPage({super.key, required this.account});

  final Account account;

  static Future<void> open(BuildContext context, Account account) =>
      Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => AccountDetailPage(account: account)));

  @override
  State<AccountDetailPage> createState() => _AccountDetailPageState();
}

class _AccountDetailPageState extends State<AccountDetailPage> with WidgetsBindingObserver {
  late var _account = widget.account;
  int _balance = 0;
  final _code = TextEditingController();
  String? _codeError;
  var _busy = false;

  BillingApi get _api => AppDeps.of(context).billingApi;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    WidgetsBinding.instance.addPostFrameCallback((_) => _refresh());
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _code.dispose();
    super.dispose();
  }

  /// Al volver del navegador (Wompi), lee de nuevo: el pago pudo llegar.
  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) _refresh();
  }

  Future<void> _refresh() async {
    try {
      final account = await _api.account(_account.id);
      final balance = await _api.balance();
      if (mounted) {
        setState(() {
          _account = account;
          _balance = balance.balance;
        });
      }
    } on Object catch (_) {
      // Se queda con lo que tenía.
    }
  }

  Future<void> _run(Future<Account> Function() action, String done) async {
    setState(() => _busy = true);
    try {
      final account = await action();
      if (!mounted) return;
      setState(() => _account = account);
      showMessage(context, done);
      await _refresh();
    } on ApiException catch (e) {
      if (!mounted) return;
      if (e.fields['code'] case final message?) {
        setState(() => _codeError = message);
      } else {
        showMessage(context, errorMessage(e));
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _payOnline() async {
    setState(() => _busy = true);
    try {
      final url = await _api.checkoutUrl(_account.id);
      final ok = await launchUrl(Uri.parse(url), mode: LaunchMode.externalApplication);
      if (!ok && mounted) showMessage(context, 'No se pudo abrir el pago en línea.');
    } on ApiException catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final account = _account;
    final text = Theme.of(context).textTheme;
    final pending = account.payments.any((p) => p.status == PaymentStatus.pending);
    return Scaffold(
      appBar: const AppTopBar(title: 'Cuenta'),
      body: RefreshIndicator(
        onRefresh: _refresh,
        child: PageBody(
          spacing: 12,
          children: [
            Row(
              children: [
                Expanded(child: Text(account.origin(formatLongDay), style: text.titleMedium)),
                AccountStatusChip(account.status),
              ],
            ),
            AccountSummary(
              account,
              onReceipt: (payment) => showReceipt(context, () => _api.receipt(account.id, payment.id)),
            ),
            if (account.isPayable) ...[
              if (pending)
                const MessageBanner(
                  'Hay un pago en línea en proceso. Te avisamos en cuanto Wompi lo confirme.',
                  tone: MessageTone.info,
                ),
              if (account.onlineEnabled)
                AppButton(label: 'Pagar en línea', icon: Icons.open_in_new, onPressed: _busy ? null : _payOnline)
              else
                Text('Paga en el local: efectivo, transferencia o tarjeta.', style: text.bodyMedium),
              if (_balance > 0)
                AppButton.outlined(
                  label: 'Usar mi saldo a favor (${formatMoney(_balance < account.due ? _balance : account.due)})',
                  onPressed: _busy
                      ? null
                      : () => _run(() => _api.payWithBalance(account.id), 'Pagamos con tu saldo a favor.'),
                ),
              if (account.discountCode case final code?)
                Row(
                  children: [
                    Expanded(child: Text('Código $code')),
                    AppButton.text(
                      label: 'Quitar',
                      onPressed: _busy ? null : () => _run(() => _api.removeCode(account.id), 'Quitamos el código.'),
                    ),
                  ],
                )
              else
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  spacing: 8,
                  children: [
                    Expanded(
                      child: AppTextField(label: 'Código de descuento', controller: _code, error: _codeError),
                    ),
                    AppButton.outlined(
                      label: 'Aplicar',
                      expand: false,
                      onPressed: _busy
                          ? null
                          : () {
                              setState(() => _codeError = null);
                              if (_code.text.trim().isEmpty) {
                                setState(() => _codeError = 'Escribe el código.');
                                return;
                              }
                              _run(() => _api.applyCode(account.id, _code.text), 'Aplicamos el código.');
                            },
                    ),
                  ],
                ),
            ],
          ],
        ),
      ),
    );
  }
}
