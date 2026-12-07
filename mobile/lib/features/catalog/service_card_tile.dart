import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import 'card_colors.dart';

/// Tarjeta del catálogo, como la de la web (`service-card.html`): todas con
/// la misma estructura; cambian el fondo, la insignia y si es destacada.
class ServiceCardTile extends StatelessWidget {
  const ServiceCardTile({super.key, required this.card, this.onTap});

  final CatalogCard card;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final image = catalogImageUrl(card.card.image);
    final (background, ink) = image == null ? cardColors(card.card.background) : (Colors.black, Colors.white);

    final media = SizedBox(
      height: card.card.featured ? 160 : 112,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (card.card.badge case final badge?)
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
              decoration: BoxDecoration(
                color: image == null ? ink : Colors.white,
                borderRadius: BorderRadius.circular(99),
              ),
              child: Text(badge.label, style: text.labelSmall?.copyWith(color: background)),
            ),
          const Spacer(),
          Text(
            card.category.toUpperCase(),
            style: text.labelSmall?.copyWith(color: ink, letterSpacing: 1, fontWeight: FontWeight.w600),
          ),
        ],
      ),
    );

    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (image != null)
              ImageBanner(url: image, padding: const EdgeInsets.all(12), child: media)
            else
              Container(padding: const EdgeInsets.all(12), color: background, child: media),
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 6,
                children: [
                  Text(card.name, style: text.titleMedium),
                  Text(
                    card.shortDescription,
                    style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                    maxLines: 3,
                    overflow: TextOverflow.ellipsis,
                  ),
                  Row(
                    children: [
                      PromoPrice(card, style: text.titleMedium?.copyWith(fontWeight: FontWeight.w700)),
                      const Spacer(),
                      Icon(Icons.schedule, size: 16, color: scheme.onSurfaceVariant),
                      const SizedBox(width: 4),
                      Text(
                        formatDuration(card.durationMin),
                        style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                      ),
                    ],
                  ),
                  if (card.hasExtras)
                    Text(
                      'Puede tener costo adicional con extras',
                      style: text.labelSmall?.copyWith(color: scheme.onSurfaceVariant),
                    ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// El precio; con promoción vigente, la insignia Promo, el precio tachado y
/// el de la promoción.
class PromoPrice extends StatelessWidget {
  const PromoPrice(this.card, {super.key, this.style, this.color});

  final CatalogCard card;
  final TextStyle? style;

  /// El color del texto tachado (sobre fondos de color).
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    if (card.promoPrice == null) return Text(formatMoney(card.price), style: style);
    return Wrap(
      spacing: 6,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Tooltip(
          message: card.promoTitle,
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
            decoration: BoxDecoration(color: scheme.tertiaryContainer, borderRadius: BorderRadius.circular(6)),
            child: Text(
              'Promo',
              style: Theme.of(context).textTheme.labelSmall?.copyWith(color: scheme.onTertiaryContainer),
            ),
          ),
        ),
        Text(
          formatMoney(card.price),
          style: Theme.of(context).textTheme.bodySmall
              ?.copyWith(decoration: TextDecoration.lineThrough, color: color ?? scheme.onSurfaceVariant),
        ),
        Text(formatMoney(card.finalPrice), style: style),
      ],
    );
  }
}
