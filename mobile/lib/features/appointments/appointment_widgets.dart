import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/status_chip.dart';

/// El color del chip de un estado de cita.
StatusTone statusTone(AppointmentStatus status) => switch (status) {
  AppointmentStatus.confirmed || AppointmentStatus.inProgress || AppointmentStatus.completed => StatusTone.success,
  AppointmentStatus.pending => StatusTone.warning,
  AppointmentStatus.rejected || AppointmentStatus.noShow => StatusTone.error,
  AppointmentStatus.cancelled => StatusTone.neutral,
};

class AppointmentStatusChip extends StatelessWidget {
  const AppointmentStatusChip(this.status, {super.key});

  final AppointmentStatus status;

  @override
  Widget build(BuildContext context) => StatusChip(label: status.label, tone: statusTone(status));
}

/// Un ítem de la cita: servicio, persona, hora, manicurista, extras y
/// precio. [trailing] son acciones (en el dashboard).
class AppointmentItemTile extends StatelessWidget {
  const AppointmentItemTile(this.item, {super.key, this.trailing});

  final AppointmentItem item;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final muted = text.bodySmall?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 4,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: 12,
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 2,
                children: [
                  Text(item.serviceName, style: text.titleMedium),
                  Text(
                    '${item.personName} · ${formatClock(item.startsAt)} – ${formatClock(item.endsAt)} · con ${item.employeeName}',
                    style: muted,
                  ),
                  if (item.extras.isNotEmpty)
                    Text('Extras: ${item.extras.map((e) => e.name).join(', ')}', style: muted),
                  if (item.statusReason case final reason?) Text('Motivo: $reason', style: muted),
                  if (item.promotionDiscount > 0)
                    Text('${item.promotionName}: −${formatMoney(item.promotionDiscount)}', style: muted),
                  if (item.requestedServiceName case final requested?) Text('Se pidió: $requested', style: muted),
                  const SizedBox(height: 4),
                  AppointmentStatusChip(item.status),
                ],
              ),
            ),
            Text(formatMoney(item.price), style: text.titleSmall),
          ],
        ),
        ?trailing,
      ],
    );
  }
}
