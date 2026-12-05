import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import 'card_colors.dart';

/// El último borrador guardado de un servicio, como lo verá el cliente
/// cuando se publique: las mismas secciones que la página pública.
class ServicePreviewPage extends StatefulWidget {
  const ServicePreviewPage({super.key, required this.serviceId});

  final String serviceId;

  @override
  State<ServicePreviewPage> createState() => _ServicePreviewPageState();
}

class _ServicePreviewPageState extends State<ServicePreviewPage> {
  late Future<ServiceDetail> _detail = _load();

  Future<ServiceDetail> _load() => AppDeps.of(context).catalogApi.preview(widget.serviceId);

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Vista previa'),
    body: FutureBuilder(
      future: _detail,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(
          message: errorMessage(error!),
          onRetry: () => setState(() => _detail = _load()),
        ),
        AsyncSnapshot(:final data?) => _DetailView(data),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );
}

class _DetailView extends StatelessWidget {
  const _DetailView(this.detail);

  final ServiceDetail detail;

  @override
  Widget build(BuildContext context) {
    final card = detail.card;
    final text = Theme.of(context).textTheme;
    final (background, ink) = cardColors(card.card.background);

    return PageBody(
      children: [
        const MessageBanner(
          'Vista previa del borrador. Los clientes todavía no ven estos cambios.',
          tone: MessageTone.info,
        ),
        Container(
          padding: const EdgeInsets.all(20),
          decoration: BoxDecoration(color: background, borderRadius: BorderRadius.circular(24)),
          child: DefaultTextStyle.merge(
            style: TextStyle(color: ink),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 8,
              children: [
                if (card.card.badge case final badge?) StatusChip(label: badge.label, tone: StatusTone.neutral),
                Text(card.category.toUpperCase(), style: text.labelMedium?.copyWith(color: ink)),
                Text(card.name, style: text.headlineMedium?.copyWith(color: ink)),
                Text(card.shortDescription, style: text.bodyLarge?.copyWith(color: ink)),
                Row(
                  spacing: 16,
                  children: [
                    Text(formatMoney(card.price), style: text.titleLarge?.copyWith(color: ink)),
                    Icon(Icons.schedule, size: 18, color: ink),
                    Text(formatDuration(card.durationMin)),
                  ],
                ),
                if (card.hasExtras) const Text('El precio puede cambiar si agregas extras.'),
              ],
            ),
          ),
        ),
        for (final section in detail.sections) ?_section(context, section),
      ],
    );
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
              Chip(
                backgroundColor: cardColors(card.card.background).$1,
                label: Text('${card.name} · ${formatMoney(card.price)}'),
              ),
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
