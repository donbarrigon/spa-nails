import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../../accounts/account_widgets.dart';
import '../widgets/dashboard_views.dart';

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
                        '${formatLongDay(account.appointmentStartsAt)} · ${formatMoney(account.total)}'
                        '${account.isPayable ? ' · falta ${formatMoney(account.due)}' : ''}',
                      ),
                      trailing: AccountStatusChip(account.status),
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

/// Una cuenta en el dashboard: cobrar (efectivo o saldo del cliente) para
/// quien atiende la cita; conceptos, descuentos, códigos, anular y devolver
/// saldo a favor para el encargado (`accounts.update`).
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
  String? _error;
  var _busy = false;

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
      if (mounted) {
        setState(() {
          _account = account;
          _balance = balance;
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

  Future<void> _cash(Account account) async {
    final amount = await _askAmount(context, title: 'Cobrar en efectivo', initial: account.due, action: 'Cobrar');
    if (amount == null) return;
    await _run(() => _api.pay(account.id, PaymentMethod.cash, amount: amount), 'Registramos el pago en efectivo.');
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
      message: 'Deja de cobrarse. Lo pagado en línea o con saldo pasa al saldo a favor del cliente.',
    );
    if (reason == null || reason.isEmpty) return;
    await _run(() => _api.voidAccount(account.id, reason), 'Anulamos la cuenta.');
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
                  Expanded(
                    child: Text(
                      'Cita del ${formatLongDay(account.appointmentStartsAt)}',
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                  ),
                  AccountStatusChip(account.status),
                ],
              ),
              if (account.paymentMethod case final method?) Text('Dijo que pagaría: ${method.label.toLowerCase()}.'),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Mostrar nombres'),
                subtitle: const Text('Agrupa las líneas por persona'),
                value: account.showNames,
                onChanged: _busy
                    ? null
                    : (on) => _run(() => _api.setShowNames(account.id, on), on ? 'Por persona.' : 'Todo junto.'),
              ),
              AccountSummary(
                account,
                lineAction: (line) => manages && !line.auto && account.status != AccountStatus.voided
                    ? IconButton(
                        tooltip: 'Quitar',
                        icon: const Icon(Icons.close, size: 18),
                        onPressed: _busy ? null : () => _run(() => _api.removeLine(line.id), 'Quitamos la línea.'),
                      )
                    : null,
              ),
              if (account.status != AccountStatus.voided)
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    if (account.isPayable)
                      AppButton(
                        label: 'Cobrar en efectivo',
                        icon: Icons.payments_outlined,
                        expand: false,
                        onPressed: _busy ? null : () => _cash(account),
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
