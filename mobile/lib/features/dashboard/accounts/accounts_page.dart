import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/deps.dart';
import '../../accounts/account_widgets.dart';
import '../widgets/dashboard_views.dart';
import '../widgets/quantity_dialog.dart';
import '../widgets/stock_item_search.dart';
import 'sale_widgets.dart';

/// Las cuentas en el dashboard: todas con `accounts.viewAny`; el resto del
/// personal ve las de las citas que atiende. Por defecto, las por cobrar.
class AccountsPage extends StatefulWidget {
  const AccountsPage({super.key});

  @override
  State<AccountsPage> createState() => _AccountsPageState();
}

class _AccountsPageState extends State<AccountsPage> {
  AccountStatus? _status = AccountStatus.pending;
  final _q = TextEditingController();
  late Future<List<Account>> _accounts = _load();

  Future<List<Account>> _load() => AppDeps.of(context).billingAdminApi.accounts(status: _status, q: _q.text);

  void _reload() => setState(() {
    _accounts = _load();
  });

  @override
  void dispose() {
    _q.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Cuentas', showMenu: true),
    body: PageBody(
      spacing: 12,
      children: [
        Wrap(
          spacing: 8,
          children: [
            for (final (status, label) in [
              (AccountStatus.pending, 'Por cobrar'),
              (AccountStatus.paid, 'Pagadas'),
              (AccountStatus.voided, 'Anuladas'),
              (null, 'Todas'),
            ])
              ChoiceChip(
                label: Text(label),
                selected: _status == status,
                onSelected: (_) {
                  _status = status;
                  _reload();
                },
              ),
          ],
        ),
        TextField(
          controller: _q,
          decoration: const InputDecoration(prefixIcon: Icon(Icons.search), hintText: 'Buscar por cliente'),
          onSubmitted: (_) => _reload(),
        ),
        FutureBuilder(
          future: _accounts,
          builder: (context, snapshot) => switch (snapshot) {
            AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
            AsyncSnapshot(data: []) => const EmptyView(
              icon: Icons.point_of_sale_outlined,
              message: 'No hay cuentas aquí.',
            ),
            AsyncSnapshot(:final data?) => Column(
              spacing: 8,
              children: [
                for (final account in data)
                  Card(
                    margin: EdgeInsets.zero,
                    child: ListTile(
                      title: Text(account.customerName),
                      subtitle: Text(
                        '${account.origin(formatLongDay)} · ${formatMoney(account.total)}'
                        '${account.isPayable ? ' · falta ${formatMoney(account.due)}' : ''}',
                      ),
                      trailing: switch (account) {
                        Account(missingStock: true) => const StatusChip(
                          label: 'Falta producto',
                          tone: StatusTone.error,
                        ),
                        Account(pendingReturns: > 0) => const StatusChip(
                          label: 'Por revisar',
                          tone: StatusTone.warning,
                        ),
                        _ => AccountStatusChip(account.status),
                      },
                      onTap: () async {
                        await StaffAccountPage.open(context, account.id);
                        _reload();
                      },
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
  );
}

/// Una cuenta en el dashboard: vender productos y cobrar (efectivo,
/// transferencia, tarjeta o saldo del cliente) para quien atiende la cita o
/// abrió la venta; conceptos, descuentos, códigos, anular y devolver saldo a
/// favor para el encargado (`accounts.update`).
class StaffAccountPage extends StatefulWidget {
  const StaffAccountPage({super.key, required this.accountId, this.account});

  final String accountId;
  final Account? account;

  static Future<void> open(BuildContext context, String accountId, {Account? account}) => Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => StaffAccountPage(accountId: accountId, account: account),
    ),
  );

  @override
  State<StaffAccountPage> createState() => _StaffAccountPageState();
}

class _StaffAccountPageState extends State<StaffAccountPage> {
  Account? _account;
  Balance? _balance;
  List<StockItem>? _products;
  String? _error;
  var _busy = false;

  bool get _sells => userCan(context, 'accounts.create') || userCan(context, 'accounts.update');

  BillingAdminApi get _api => AppDeps.of(context).billingAdminApi;

  @override
  void initState() {
    super.initState();
    _account = widget.account;
    WidgetsBinding.instance.addPostFrameCallback((_) => _load());
  }

  Future<void> _load() async {
    final seesBalance = userCan(context, 'accounts.viewAny');
    try {
      final account = await _api.account(widget.accountId);
      Balance? balance;
      if (account.userId case final userId? when seesBalance) {
        balance = await _api.balanceOf(userId);
      }
      var products = _products;
      if (products == null && _sells && account.status != AccountStatus.voided) {
        products = StockItem.of(await _api.saleProducts());
      }
      if (mounted) {
        setState(() {
          _account = account;
          _balance = balance;
          _products = products;
          _error = null;
        });
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorMessage(e));
    }
  }

  Future<void> _run(Future<Object?> Function() action, String done) async {
    setState(() => _busy = true);
    try {
      await action();
      if (mounted) showMessage(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _charge(Account account) async {
    final payment = await askPayment(context, due: account.due);
    if (payment == null) return;
    await _run(
      () => _api.pay(
        account.id,
        payment.method,
        amount: payment.amount,
        receipt: payment.receipt,
        receiptName: payment.receiptName,
      ),
      'Registramos el pago (${payment.method.label.toLowerCase()}).',
    );
  }

  Future<void> _sell(Account account, StockItem item) async {
    final quantity = await askQuantity(context, title: item.name, quantity: 1);
    if (quantity == null) return;
    await _run(() => _api.addProduct(account.id, item.variant.id!, quantity: quantity), 'Agregamos ${item.name}.');
    _refreshStock();
  }

  Future<void> _changeQuantity(AccountLine line) async {
    final quantity = await askQuantity(context, title: line.description, quantity: line.quantity);
    if (quantity == null || quantity == line.quantity) return;
    await _run(() => _api.setLineQuantity(line.id, quantity), 'Cambiamos la cantidad.');
    _refreshStock();
  }

  Future<void> _removeLine(AccountLine line) async {
    await _run(() => _api.removeLine(line.id), line.isProduct ? 'Quitamos el producto.' : 'Quitamos la línea.');
    if (line.isProduct) _refreshStock();
  }

  /// Vuelve a leer las existencias para el buscador después de vender.
  Future<void> _refreshStock() async {
    try {
      final products = StockItem.of(await _api.saleProducts());
      if (mounted) setState(() => _products = products);
    } on Object {
      // Se queda con las de antes: el servidor no deja vender de más.
    }
  }

  Widget? _lineAction(Account account, AccountLine line, {required bool manages}) {
    if (account.status == AccountStatus.voided || line.auto) return null;
    if (line.isProduct && _sells) {
      return Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          IconButton(
            tooltip: 'Cambiar la cantidad',
            icon: const Icon(Icons.edit_outlined, size: 18),
            onPressed: _busy ? null : () => _changeQuantity(line),
          ),
          IconButton(
            tooltip: 'Quitar',
            icon: const Icon(Icons.close, size: 18),
            onPressed: _busy ? null : () => _removeLine(line),
          ),
        ],
      );
    }
    if (line.isProduct || !manages) return null;
    return IconButton(
      tooltip: 'Quitar',
      icon: const Icon(Icons.close, size: 18),
      onPressed: _busy ? null : () => _removeLine(line),
    );
  }

  Future<void> _withBalance(Account account, int balance) async {
    final amount = await _askAmount(
      context,
      title: 'Pagar con el saldo a favor',
      initial: balance < account.due ? balance : account.due,
      action: 'Pagar',
    );
    if (amount == null) return;
    await _run(() => _api.pay(account.id, PaymentMethod.balance, amount: amount), 'Pagamos con el saldo a favor.');
  }

  Future<void> _addLine(Account account) async {
    final line = await showDialog<_ManualLine>(context: context, builder: (_) => const _LineDialog());
    if (line == null) return;
    await _run(
      () => _api.addLine(
        account.id,
        discount: line.discount,
        description: line.description,
        amount: line.amount,
        reason: line.reason,
      ),
      line.discount ? 'Agregamos el descuento.' : 'Agregamos el cargo.',
    );
  }

  Future<void> _code(Account account) async {
    final code = await _askText(context, title: 'Código de descuento', label: 'Código', action: 'Aplicar');
    if (code == null || code.isEmpty) return;
    await _run(() => _api.applyCode(account.id, code), 'Aplicamos el código.');
  }

  Future<void> _void(Account account) async {
    final reason = await _askText(
      context,
      title: 'Anular la cuenta',
      label: 'Motivo',
      action: 'Anular',
      message:
          'Deja de cobrarse. Lo pagado que no fue en efectivo pasa al saldo a favor del cliente. Los productos '
          'que ya salieron quedan por revisar: después dices si volvieron a la tienda.',
    );
    if (reason == null || reason.isEmpty) return;
    await _run(() => _api.voidAccount(account.id, reason), 'Anulamos la cuenta.');
  }

  Future<void> _review(AccountLine line, {required bool returned}) => _run(
    () => _api.reviewReturn(line.id, returned: returned),
    returned ? '${line.description} volvió a la tienda.' : 'Anotamos que ${line.description} no volvió.',
  );

  /// Lo que ya salió de la tienda en la cuenta anulada: el encargado dice si
  /// volvió.
  Widget _returns(Account account, {required bool manages}) {
    final text = Theme.of(context).textTheme;
    final lines = [
      for (final line in account.lines)
        if (line.returnStatus != null) line,
    ];
    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 8,
          children: [
            Text('Productos de la cuenta anulada', style: text.titleSmall),
            if (account.pendingReturns > 0)
              Text(
                manages
                    ? 'Revisa si los tienes en el local antes de devolverlos a la tienda.'
                    : 'El encargado revisa si volvieron a la tienda.',
                style: text.bodySmall,
              ),
            for (final line in lines)
              Wrap(
                spacing: 8,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Text('${line.stockOut} × ${line.description}'),
                  StatusChip(
                    label: line.returnStatus!.label,
                    tone: switch (line.returnStatus!) {
                      ReturnStatus.pending => StatusTone.warning,
                      ReturnStatus.returned => StatusTone.success,
                      ReturnStatus.kept => StatusTone.neutral,
                    },
                  ),
                  if (manages && line.returnStatus == ReturnStatus.pending) ...[
                    AppButton.outlined(
                      label: 'Volvió',
                      expand: false,
                      onPressed: _busy ? null : () => _review(line, returned: true),
                    ),
                    AppButton.text(label: 'No volvió', onPressed: _busy ? null : () => _review(line, returned: false)),
                  ],
                ],
              ),
          ],
        ),
      ),
    );
  }

  /// Se pagó en línea pero ya no quedaba todo en la tienda.
  Widget _missing(Account account, {required bool manages}) {
    final scheme = Theme.of(context).colorScheme;
    final missing = [
      for (final line in account.lines)
        if (line.isProduct && line.missing > 0) line,
    ];
    return Card(
      margin: EdgeInsets.zero,
      color: scheme.errorContainer,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 8,
          children: [
            Text(
              'Falta producto',
              style: Theme.of(context).textTheme.titleSmall?.copyWith(color: scheme.onErrorContainer),
            ),
            Text(
              'Se pagó en línea, pero en la tienda ya no quedaba: '
              '${missing.map((line) => '${line.missing} × ${line.description}').join(', ')}. '
              'Cuando llegue, sácalo de la tienda; si no llega, baja la cantidad y lo pagado pasa al saldo a favor.',
              style: TextStyle(color: scheme.onErrorContainer),
            ),
            if (manages)
              Align(
                alignment: Alignment.centerLeft,
                child: AppButton(
                  label: 'Sacar de la tienda',
                  icon: Icons.inventory_2_outlined,
                  expand: false,
                  onPressed: _busy
                      ? null
                      : () => _run(() => _api.takeMissingStock(account.id), 'Sacamos lo que había.'),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Future<void> _refund(String userId, int balance) async {
    final amount = await _askAmount(context, title: 'Devolver saldo a favor', initial: balance, action: 'Siguiente');
    if (amount == null || !mounted) return;
    final note = await _askText(
      context,
      title: 'Cómo se devolvió',
      label: 'Medio y referencia',
      action: 'Registrar',
      message: 'Efectivo, transferencia, Nequi o reverso en Wompi: lo hiciste fuera de la app.',
    );
    if (note == null || note.isEmpty) return;
    await _run(() => _api.refund(userId, amount, note), 'Registramos la devolución.');
  }

  @override
  Widget build(BuildContext context) {
    final account = _account;
    final manages = userCan(context, 'accounts.update');
    return Scaffold(
      appBar: AppTopBar(title: account?.customerName ?? 'Cuenta'),
      body: switch ((account, _error)) {
        (null, final error?) => FailureView(message: error, onRetry: _load),
        (null, _) => const Center(child: CircularProgressIndicator()),
        (final account?, _) => RefreshIndicator(
          onRefresh: _load,
          child: PageBody(
            spacing: 12,
            children: [
              Row(
                children: [
                  Expanded(child: Text(account.origin(formatLongDay), style: Theme.of(context).textTheme.titleMedium)),
                  AccountStatusChip(account.status),
                ],
              ),
              if (account.paymentMethod case final method?) Text('Dijo que pagaría: ${method.label.toLowerCase()}.'),
              if (!account.isSale)
                SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  title: const Text('Mostrar nombres'),
                  subtitle: const Text('Agrupa las líneas por persona'),
                  value: account.showNames,
                  onChanged: _busy
                      ? null
                      : (on) => _run(() => _api.setShowNames(account.id, on), on ? 'Por persona.' : 'Todo junto.'),
                ),
              if (_products case final products? when _sells && account.status != AccountStatus.voided)
                StockItemSearch(
                  items: products,
                  enabled: !_busy,
                  describe: (item) => '${formatMoney(item.variant.price)} · ${item.variant.stockStore} en tienda',
                  onPicked: (item) => _sell(account, item),
                  onMissing: (code) => showMessage(context, 'Ningún producto de venta tiene el código $code.'),
                ),
              if (account.isSale && account.lines.isEmpty) const Text('Escanea o busca los productos que lleva.'),
              AccountSummary(
                account,
                lineAction: (line) => _lineAction(account, line, manages: manages),
                onReceipt: (payment) => showReceipt(context, () => _api.receipt(account.id, payment.id)),
              ),
              if (account.missingStock) _missing(account, manages: manages),
              if (account.lines.any((line) => line.returnStatus != null)) _returns(account, manages: manages),
              if (account.status != AccountStatus.voided)
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    if (account.isPayable)
                      AppButton(
                        label: 'Cobrar',
                        icon: Icons.payments_outlined,
                        expand: false,
                        onPressed: _busy ? null : () => _charge(account),
                      ),
                    if (account.isPayable && (_balance?.balance ?? 0) > 0)
                      AppButton.outlined(
                        label: 'Usar saldo (${formatMoney(_balance!.balance)})',
                        expand: false,
                        onPressed: _busy ? null : () => _withBalance(account, _balance!.balance),
                      ),
                    if (manages) ...[
                      AppButton.outlined(
                        label: 'Cargo o descuento',
                        icon: Icons.add,
                        expand: false,
                        onPressed: _busy ? null : () => _addLine(account),
                      ),
                      if (account.isPayable && account.discountCode == null)
                        AppButton.text(label: 'Código', onPressed: _busy ? null : () => _code(account)),
                      if (account.discountCode case final code? when account.status == AccountStatus.pending)
                        AppButton.text(
                          label: 'Quitar código $code',
                          onPressed: _busy
                              ? null
                              : () => _run(() => _api.removeCode(account.id), 'Quitamos el código.'),
                        ),
                      AppButton.text(label: 'Anular', onPressed: _busy ? null : () => _void(account)),
                    ],
                  ],
                ),
              if (_balance case final balance? when balance.balance > 0 || balance.movements.isNotEmpty) ...[
                const Divider(),
                Text(
                  'Saldo a favor de ${account.customerName}: ${formatMoney(balance.balance)}',
                  style: Theme.of(context).textTheme.titleSmall,
                ),
                for (final movement in balance.movements.take(5))
                  Text(
                    '${movement.kind.label} · ${formatMoney(movement.amount)}'
                    '${movement.note.isEmpty ? '' : ' · ${movement.note}'}',
                  ),
                if (manages && balance.balance > 0)
                  AppButton.text(
                    label: 'Registrar devolución',
                    onPressed: _busy ? null : () => _refund(account.userId!, balance.balance),
                  ),
              ],
              const SizedBox(height: 64),
            ],
          ),
        ),
      },
    );
  }
}

final class _ManualLine {
  const _ManualLine(this.discount, this.description, this.amount, this.reason);

  final bool discount;
  final String description;
  final int amount;
  final String reason;
}

/// Un cargo o descuento con precio libre y motivo obligatorio.
class _LineDialog extends StatefulWidget {
  const _LineDialog();

  @override
  State<_LineDialog> createState() => _LineDialogState();
}

class _LineDialogState extends State<_LineDialog> {
  var _discount = false;
  final _description = TextEditingController();
  final _amount = TextEditingController();
  final _reason = TextEditingController();
  Map<String, String> _errors = const {};

  @override
  void dispose() {
    _description.dispose();
    _amount.dispose();
    _reason.dispose();
    super.dispose();
  }

  void _submit() {
    final amount = int.tryParse(_amount.text) ?? 0;
    final errors = {
      if (_description.text.trim().isEmpty) 'description': 'Escribe el concepto.',
      if (amount <= 0) 'amount': 'Escribe el valor.',
      if (_reason.text.trim().isEmpty) 'reason': 'Escribe el motivo.',
    };
    if (errors.isNotEmpty) return setState(() => _errors = errors);
    Navigator.of(context).pop(_ManualLine(_discount, _description.text.trim(), amount, _reason.text.trim()));
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Cargo o descuento'),
    content: SizedBox(
      width: 420,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          SegmentedButton<bool>(
            segments: const [
              ButtonSegment(value: false, label: Text('Cargo')),
              ButtonSegment(value: true, label: Text('Descuento')),
            ],
            selected: {_discount},
            onSelectionChanged: (s) => setState(() => _discount = s.first),
          ),
          AppTextField(label: 'Concepto', controller: _description, maxLength: 160, error: _errors['description']),
          AppTextField(
            label: 'Valor (pesos)',
            controller: _amount,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
            error: _errors['amount'],
          ),
          AppTextField(label: 'Motivo', controller: _reason, maxLength: 300, error: _errors['reason']),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Agregar', expand: false, onPressed: _submit),
    ],
  );
}

/// Pide un monto en pesos; `null` si se cerró.
Future<int?> _askAmount(BuildContext context, {required String title, required int initial, required String action}) {
  return showDialog<int>(
    context: context,
    builder: (_) => _AmountDialog(title: title, initial: initial, action: action),
  );
}

class _AmountDialog extends StatefulWidget {
  const _AmountDialog({required this.title, required this.initial, required this.action});

  final String title;
  final int initial;
  final String action;

  @override
  State<_AmountDialog> createState() => _AmountDialogState();
}

class _AmountDialogState extends State<_AmountDialog> {
  late final _amount = TextEditingController(text: '${widget.initial}');

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.title),
    content: SizedBox(
      width: 360,
      child: AppTextField(
        label: 'Valor (pesos)',
        controller: _amount,
        keyboardType: TextInputType.number,
        inputFormatters: [FilteringTextInputFormatter.digitsOnly],
      ),
    ),
    actions: [
      AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
      AppButton(
        label: widget.action,
        expand: false,
        onPressed: () => Navigator.of(context).pop(int.tryParse(_amount.text) ?? 0),
      ),
    ],
  );
}

/// Pide un texto; `null` si se cerró.
Future<String?> _askText(
  BuildContext context, {
  required String title,
  required String label,
  required String action,
  String message = '',
}) => showDialog<String>(
  context: context,
  builder: (_) => _TextDialog(title: title, label: label, action: action, message: message),
);

class _TextDialog extends StatefulWidget {
  const _TextDialog({required this.title, required this.label, required this.action, required this.message});

  final String title;
  final String label;
  final String action;
  final String message;

  @override
  State<_TextDialog> createState() => _TextDialogState();
}

class _TextDialogState extends State<_TextDialog> {
  final _text = TextEditingController();

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.title),
    content: SizedBox(
      width: 400,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 12,
        children: [
          if (widget.message.isNotEmpty) Text(widget.message),
          AppTextField(label: widget.label, controller: _text, maxLength: 300),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: widget.action, expand: false, onPressed: () => Navigator.of(context).pop(_text.text.trim())),
    ],
  );
}
