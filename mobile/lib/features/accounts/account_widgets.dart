import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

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

/// Las líneas de la cuenta (por persona si muestra los nombres), el total,
/// los pagos y lo que falta. [lineAction] pone una acción en cada línea
/// (quitar, en el dashboard).
class AccountSummary extends StatelessWidget {
  const AccountSummary(this.account, {super.key, this.lineAction});

  final Account account;
  final Widget? Function(AccountLine line)? lineAction;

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
        for (final payment in account.payments)
          if (payment.status != PaymentStatus.declined)
            row(
              '${payment.method.label} · ${formatLongDay(payment.createdAt)}'
              '${payment.status == PaymentStatus.pending ? ' · en proceso' : ''}',
              formatMoney(payment.amount),
              style: muted,
            ),
        if (account.credited > 0) row('Pasó a saldo a favor', formatMoney(account.credited), style: muted),
        if (account.isPayable) row('Falta', formatMoney(account.due), style: text.titleMedium),
        if (account.voidReason.isNotEmpty) Text('Anulada: ${account.voidReason}', style: muted),
      ],
    );
  }
}
