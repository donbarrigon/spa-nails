import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';

/// Pide una cantidad de [min] a [max]; `null` si se canceló.
Future<int?> askQuantity(
  BuildContext context, {
  required String title,
  required int quantity,
  int min = 1,
  int max = 99999,
}) => showDialog<int>(
  context: context,
  builder: (_) => _QuantityDialog(title: title, quantity: quantity, min: min, max: max),
);

class _QuantityDialog extends StatefulWidget {
  const _QuantityDialog({required this.title, required this.quantity, required this.min, required this.max});

  final String title;
  final int quantity;
  final int min;
  final int max;

  @override
  State<_QuantityDialog> createState() => _QuantityDialogState();
}

class _QuantityDialogState extends State<_QuantityDialog> {
  late final _quantity = TextEditingController(text: '${widget.quantity}')
    ..selection = TextSelection(baseOffset: 0, extentOffset: '${widget.quantity}'.length);
  String? _error;

  @override
  void dispose() {
    _quantity.dispose();
    super.dispose();
  }

  void _save() {
    final quantity = int.tryParse(_quantity.text);
    if (quantity == null || quantity < widget.min) {
      setState(() => _error = 'Escribe ${widget.min} o más.');
    } else if (quantity > widget.max) {
      setState(() => _error = 'Máximo ${widget.max}.');
    } else {
      Navigator.of(context).pop(quantity);
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.title),
    content: AppTextField(
      label: 'Cantidad',
      controller: _quantity,
      autofocus: true,
      error: _error,
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(5)],
      onSubmitted: (_) => _save(),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Guardar', expand: false, onPressed: _save),
    ],
  );
}
