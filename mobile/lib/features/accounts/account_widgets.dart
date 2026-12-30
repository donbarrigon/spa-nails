import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_button.dart';
import '../../components/status_chip.dart';

StatusTone accountTone(AccountStatus status) => switch (status) {
  AccountStatus.paid => StatusTone.success,
  AccountStatus.voided => StatusTone.neutral,
  AccountStatus.pending => StatusTone.warning,
};

class AccountStatusChip extends StatelessWidget {
  const AccountStatusChip(this.status, {super.key});

  final AccountStatus status;

  @override
  Widget build(BuildContext context) => StatusChip(label: status.label, tone: accountTone(status));
}

/// Muestra la imagen de un pago que trae [load].
Future<void> showReceipt(BuildContext context, Future<Uint8List> Function() load) => showDialog<void>(
  context: context,
  builder: (context) => AlertDialog(
    title: const Text('Imagen del pago'),
    content: SizedBox(
      width: 420,
      child: FutureBuilder(
        future: load(),
        builder: (context, snapshot) => switch (snapshot) {
          AsyncSnapshot(hasError: true) => const Text('No pudimos cargar la imagen.'),
          AsyncSnapshot(:final data?) => InteractiveViewer(child: Image.memory(data, fit: BoxFit.contain)),
          _ => const SizedBox(height: 120, child: Center(child: CircularProgressIndicator())),
        },
      ),
    ),
    actions: [AppButton.text(label: 'Cerrar', onPressed: () => Navigator.of(context).pop())],
  ),
);

/// Las líneas de la cuenta (por persona si muestra los nombres), el total,
/// el IVA incluido, los pagos y lo que falta. [lineAction] pone una acción en
/// cada línea (cantidad o quitar, en el dashboard) y [onReceipt] abre la
/// imagen de un pago.
class AccountSummary extends StatelessWidget {
  const AccountSummary(this.account, {super.key, this.lineAction, this.onReceipt});

  final Account account;
  final Widget? Function(AccountLine line)? lineAction;
  final void Function(AccountPayment payment)? onReceipt;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final muted = text.bodySmall?.copyWith(color: scheme.onSurfaceVariant);
    Widget row(String label, String value, {TextStyle? style}) => Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        Text(label, style: style),
        Text(value, style: style),
      ],
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 12,
      children: [
        for (final MapEntry(key: person, value: lines) in account.groups.entries)
          Card(
            margin: EdgeInsets.zero,
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                spacing: 6,
                children: [
                  if (person.isNotEmpty) Text(person, style: text.titleSmall),
                  for (final line in lines)
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      spacing: 8,
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(line.description),
                              if (line.quantity != 1)
                                Text('${line.quantity} × ${formatMoney(line.unitPrice)}', style: muted),
                              if (line.reason.isNotEmpty) Text(line.reason, style: muted),
                            ],
                          ),
                        ),
                        Text(
                          formatMoney(line.amount),
                          style: line.amount < 0 ? TextStyle(color: scheme.primary) : null,
                        ),
                        ?lineAction?.call(line),
                      ],
                    ),
                ],
              ),
            ),
          ),
        row('Total', formatMoney(account.total), style: text.titleLarge),
        if (account.tax > 0) row('IVA incluido', formatMoney(account.tax), style: muted),
        for (final payment in account.payments)
          if (payment.status != PaymentStatus.declined)
            Row(
              children: [
                Expanded(
                  child: Text(
                    '${payment.method.label} · ${formatLongDay(payment.createdAt)}'
                    '${payment.status == PaymentStatus.pending ? ' · en proceso' : ''}',
                    style: muted,
                  ),
                ),
                if (payment.hasReceipt && onReceipt != null)
                  IconButton(
                    tooltip: 'Ver la imagen del pago',
                    visualDensity: VisualDensity.compact,
                    icon: const Icon(Icons.image_outlined, size: 18),
                    onPressed: () => onReceipt!(payment),
                  ),
                Text(formatMoney(payment.amount), style: muted),
              ],
            ),
        if (account.credited > 0) row('Pasó a saldo a favor', formatMoney(account.credited), style: muted),
        if (account.isPayable) row('Falta', formatMoney(account.due), style: text.titleMedium),
        if (account.voidReason.isNotEmpty) Text('Anulada: ${account.voidReason}', style: muted),
      ],
    );
  }
}
