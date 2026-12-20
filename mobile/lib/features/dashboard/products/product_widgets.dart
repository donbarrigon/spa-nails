import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../core/api.dart';

/// La foto de un producto en cuadro; sin foto, un ícono.
class ProductThumb extends StatelessWidget {
  const ProductThumb({super.key, required this.url, this.size = 48});

  final String url;
  final double size;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final empty = ColoredBox(
      color: scheme.surfaceContainerHighest,
      child: Icon(Icons.inventory_2_outlined, color: scheme.onSurfaceVariant),
    );
    return ClipRRect(
      borderRadius: BorderRadius.circular(8),
      child: SizedBox.square(
        dimension: size,
        child: switch (backendUrl(url)) {
          final url? => Image.network(url, fit: BoxFit.cover, errorBuilder: (_, _, _) => empty),
          null => empty,
        },
      ),
    );
  }
}

/// Campo de texto que sugiere los valores que ya se usan ([options]), para no
/// escribir la misma marca o categoría de dos formas.
class SuggestField extends StatelessWidget {
  const SuggestField({
    super.key,
    required this.label,
    required this.controller,
    required this.focusNode,
    required this.options,
    required this.maxLength,
    this.hint,
    this.error,
  });

  final String label;
  final TextEditingController controller;
  final FocusNode focusNode;
  final Iterable<String> options;
  final int maxLength;
  final String? hint;
  final String? error;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) => RawAutocomplete<String>(
      textEditingController: controller,
      focusNode: focusNode,
      optionsBuilder: (value) {
        final query = foldText(value.text);
        return [
          for (final option in options)
            if (foldText(option).contains(query) && option != value.text) option,
        ];
      },
      fieldViewBuilder: (context, controller, focusNode, _) => TextField(
        controller: controller,
        focusNode: focusNode,
        maxLength: maxLength,
        textCapitalization: TextCapitalization.sentences,
        decoration: InputDecoration(labelText: label, hintText: hint, errorText: error, counterText: ''),
      ),
      optionsViewBuilder: (context, onSelected, options) => Align(
        alignment: Alignment.topLeft,
        child: Material(
          elevation: 4,
          borderRadius: BorderRadius.circular(12),
          clipBehavior: Clip.antiAlias,
          child: ConstrainedBox(
            constraints: BoxConstraints(maxWidth: constraints.maxWidth, maxHeight: 200),
            child: ListView(
              padding: EdgeInsets.zero,
              shrinkWrap: true,
              children: [for (final option in options) ListTile(title: Text(option), onTap: () => onSelected(option))],
            ),
          ),
        ),
      ),
    ),
  );
}
