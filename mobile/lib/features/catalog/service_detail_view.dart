import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/page_body.dart';
import '../../components/status_chip.dart';
import 'card_colors.dart';
import 'service_card_tile.dart';

/// El detalle de un servicio como lo ve el cliente: la tarjeta grande y las
/// secciones en orden. Lo usan la página pública y la vista previa del
/// borrador, para que se vean igual.
class ServiceDetailView extends StatelessWidget {
  const ServiceDetailView(this.detail, {super.key, this.banner, this.onRecommended});

  final ServiceDetail detail;

  /// Aviso sobre la tarjeta (en la vista previa: "los clientes no lo ven").
  final Widget? banner;

  /// Al tocar un recomendado; `null` = solo se muestran.
  final ValueChanged<CatalogCard>? onRecommended;

  @override
  Widget build(BuildContext context) {
    final card = detail.card;
    final text = Theme.of(context).textTheme;
    final image = catalogImageUrl(card.card.image);
    final (background, ink) = image == null ? cardColors(card.card.background) : (Colors.transparent, Colors.white);

    final hero = DefaultTextStyle.merge(
      style: TextStyle(color: ink),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 8,
        children: [
          if (card.card.badge case final badge?)
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
              decoration: BoxDecoration(
                color: image == null ? ink : Colors.white,
                borderRadius: BorderRadius.circular(99),
              ),
              child: Text(
                badge.label,
                style: text.labelSmall?.copyWith(color: image == null ? background : Colors.black),
              ),
            ),
          if (image != null) const SizedBox(height: 96),
          Text(card.category.toUpperCase(), style: text.labelMedium?.copyWith(color: ink)),
          Text(card.name, style: text.headlineMedium?.copyWith(color: ink)),
          Text(card.shortDescription, style: text.bodyLarge?.copyWith(color: ink)),
          Wrap(
            spacing: 16,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              PromoPrice(
                card,
                style: text.titleLarge?.copyWith(color: ink),
                color: ink,
              ),
              Row(
                mainAxisSize: MainAxisSize.min,
                spacing: 6,
                children: [
                  Icon(Icons.schedule, size: 18, color: ink),
                  Text(formatDuration(card.durationMin)),
                ],
              ),
            ],
          ),
          if (card.hasExtras) const Text('El precio puede cambiar si agregas extras.'),
        ],
      ),
    );
    final radius = BorderRadius.circular(24);

    final body = PageBody(
      children: [
        ?banner,
        if (image != null)
          ImageBanner(url: image, borderRadius: radius, padding: const EdgeInsets.all(20), child: hero)
        else
          Container(
            padding: const EdgeInsets.all(20),
            decoration: BoxDecoration(color: background, borderRadius: radius),
            child: hero,
          ),
        for (final section in detail.sections) ?_section(context, section),
      ],
    );

    // El fondo de la página: su imagen, su color o el normal.
    return switch ((catalogImageUrl(card.card.pageImage), card.card.pageBackground)) {
      (final url?, _) => DecoratedBox(
        decoration: BoxDecoration(
          image: DecorationImage(image: NetworkImage(url), fit: BoxFit.cover),
        ),
        child: body,
      ),
      (null, final color?) => ColoredBox(color: cardColors(color).$1, child: body),
      _ => body,
    };
  }

  /// La sección como en la página pública; `null` si no se muestra (sin
  /// extras activos, sin recomendados publicados, la galería).
  Widget? _section(BuildContext context, Section section) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;

    Widget list(List<String> items, IconData icon, Color color) => Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      spacing: 6,
      children: [
        for (final item in items)
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 8,
            children: [
              Icon(icon, size: 20, color: color),
              Expanded(child: Text(item)),
            ],
          ),
      ],
    );

    final (title, body) = switch (section.type) {
      SectionType.process => (
        section.title,
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: 6,
          children: [for (final (i, step) in section.steps.indexed) Text('${i + 1}. $step')],
        ),
      ),
      SectionType.extras when detail.extras.isNotEmpty => (
        section.title,
        Column(
          children: [
            for (final extra in detail.extras)
              ListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(extra.name),
                subtitle: extra.description.isEmpty ? null : Text(extra.description),
                trailing: Text(
                  '+${formatMoney(extra.price)}\n${formatDuration(extra.durationMin)}',
                  textAlign: TextAlign.end,
                ),
              ),
          ],
        ),
      ),
      SectionType.recommended when detail.recommended.isNotEmpty => (
        section.title,
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            for (final card in detail.recommended)
              _RecommendedChip(card: card, onTap: onRecommended == null ? null : () => onRecommended!(card)),
          ],
        ),
      ),
      SectionType.includes => (
        'Qué incluye',
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: 8,
          children: [
            list(section.included, Icons.check, scheme.primary),
            if (section.excluded.isNotEmpty) ...[
              Text('NO INCLUYE', style: text.labelMedium),
              list(section.excluded, Icons.close, scheme.error),
            ],
          ],
        ),
      ),
      SectionType.aftercare => (
        'Cuidados',
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: 8,
          children: [
            Text(section.text),
            Wrap(
              spacing: 8,
              children: [
                if (section.lastsDays case final days?)
                  StatusChip(label: 'Dura hasta $days días', tone: StatusTone.neutral),
                if (section.touchUpDays case final days?)
                  StatusChip(label: 'Retoque cada $days días', tone: StatusTone.neutral),
              ],
            ),
          ],
        ),
      ),
      SectionType.warnings => ('Antes de reservar', list(section.items, Icons.warning_amber, scheme.error)),
      SectionType.faq => (
        'Preguntas frecuentes',
        Column(
          children: [
            for (final item in section.faq)
              ExpansionTile(
                tilePadding: EdgeInsets.zero,
                title: Text(item.question),
                expandedAlignment: Alignment.centerLeft,
                children: [Text(item.answer)],
              ),
          ],
        ),
      ),
      SectionType.text => (section.title, LimitedMarkdown(section.text)),
      _ => ('', null),
    };
    if (body == null) return null;

    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 12,
          children: [
            if (title.isNotEmpty) Text(title, style: text.titleLarge),
            body,
          ],
        ),
      ),
    );
  }
}

/// Un servicio recomendado con los colores de su tarjeta: el texto va con
/// el color de la paleta, no el del tema, para que se lea en modo oscuro.
class _RecommendedChip extends StatelessWidget {
  const _RecommendedChip({required this.card, this.onTap});

  final CatalogCard card;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final (background, ink) = cardColors(card.card.background);
    final text = Theme.of(context).textTheme;

    return Material(
      color: background,
      shape: const StadiumBorder(),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            spacing: 6,
            children: [
              Flexible(
                child: Text(
                  card.name,
                  style: text.labelLarge?.copyWith(color: ink),
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              Text(
                formatMoney(card.price),
                style: text.labelLarge?.copyWith(color: ink, fontWeight: FontWeight.w700),
              ),
              if (onTap != null) Icon(Icons.chevron_right, size: 18, color: ink),
            ],
          ),
        ),
      ),
    );
  }
}

/// El Markdown limitado del texto libre, como lo pinta la web: párrafos
/// separados por una línea en blanco, listas con "- ", **negrita** y *cursiva*.
class LimitedMarkdown extends StatelessWidget {
  const LimitedMarkdown(this.source, {super.key});

  final String source;

  @override
  Widget build(BuildContext context) {
    final blocks = [
      for (final block in source.replaceAll('\r\n', '\n').split(RegExp(r'\n\s*\n')))
        [
          for (final line in block.split('\n'))
            if (line.trim().isNotEmpty) line.trim(),
        ],
    ].where((lines) => lines.isNotEmpty);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      spacing: 8,
      children: [
        for (final lines in blocks)
          if (lines.every((line) => line.startsWith('- ')))
            for (final line in lines)
              Text.rich(
                TextSpan(
                  children: [
                    const TextSpan(text: '•  '),
                    ..._inline(line.substring(2)),
                  ],
                ),
              )
          else
            Text.rich(TextSpan(children: _inline(lines.join('\n')))),
      ],
    );
  }

  static final _marks = RegExp(r'\*\*([^*\n]+)\*\*|\*([^*\n]+)\*');

  static List<TextSpan> _inline(String text) {
    final spans = <TextSpan>[];
    var at = 0;
    for (final match in _marks.allMatches(text)) {
      spans.add(TextSpan(text: text.substring(at, match.start)));
      spans.add(
        match.group(1) != null
            ? TextSpan(
                text: match.group(1),
                style: const TextStyle(fontWeight: FontWeight.w700),
              )
            : TextSpan(
                text: match.group(2),
                style: const TextStyle(fontStyle: FontStyle.italic),
              ),
      );
      at = match.end;
    }
    spans.add(TextSpan(text: text.substring(at)));
    return spans;
  }
}
