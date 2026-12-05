import 'package:flutter/widgets.dart';
import 'package:shared/shared.dart';

/// Una sección mientras se edita. Las listas van una por línea; las preguntas
/// frecuentes, la pregunta en una línea y la respuesta debajo, con una línea
/// en blanco entre preguntas.
class SectionDraft {
  SectionDraft(Section section)
    : type = section.type,
      title = TextEditingController(text: section.title),
      lines = TextEditingController(
        text: switch (section.type) {
          SectionType.process => section.steps,
          SectionType.includes => section.included,
          SectionType.warnings => section.items,
          _ => const <String>[],
        }.join('\n'),
      ),
      otherLines = TextEditingController(text: section.excluded.join('\n')),
      text = TextEditingController(text: section.text),
      lastsDays = TextEditingController(text: section.lastsDays?.toString() ?? ''),
      touchUpDays = TextEditingController(text: section.touchUpDays?.toString() ?? ''),
      faq = TextEditingController(text: section.faq.map((item) => '${item.question}\n${item.answer}').join('\n\n')),
      serviceIds = {...section.serviceIds};

  final SectionType type;
  final TextEditingController title;

  /// Pasos, lo que incluye o las advertencias.
  final TextEditingController lines;

  /// Lo que no incluye.
  final TextEditingController otherLines;

  /// Recomendaciones de cuidados o el cuerpo del texto libre.
  final TextEditingController text;
  final TextEditingController lastsDays;
  final TextEditingController touchUpDays;
  final TextEditingController faq;
  final Set<String> serviceIds;

  /// Clave estable para reordenar sin perder lo escrito.
  final key = UniqueKey();

  Section toSection() => Section(
    type: type,
    title: title.text.trim(),
    steps: type == SectionType.process ? _lines(lines.text) : const [],
    included: type == SectionType.includes ? _lines(lines.text) : const [],
    excluded: type == SectionType.includes ? _lines(otherLines.text) : const [],
    items: type == SectionType.warnings ? _lines(lines.text) : const [],
    serviceIds: type == SectionType.recommended ? serviceIds.toList() : const [],
    text: text.text.trim(),
    lastsDays: int.tryParse(lastsDays.text.trim()),
    touchUpDays: int.tryParse(touchUpDays.text.trim()),
    faq: type == SectionType.faq ? _faq(faq.text) : const [],
  );

  void dispose() {
    for (final controller in [title, lines, otherLines, text, lastsDays, touchUpDays, faq]) {
      controller.dispose();
    }
  }

  static List<String> _lines(String text) => [
    for (final line in text.split('\n'))
      if (line.trim().isNotEmpty) line.trim(),
  ];

  static List<FaqItem> _faq(String text) => [
    for (final block in text.split(RegExp(r'\n\s*\n')))
      if (_lines(block) case [final question, ...final answer]) FaqItem(question: question, answer: answer.join('\n')),
  ];
}
