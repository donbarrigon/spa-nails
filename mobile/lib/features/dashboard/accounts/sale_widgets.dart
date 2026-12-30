import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:image_picker/image_picker.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../core/deps.dart';

/// Un cobro en el local: cómo, cuánto y la imagen del pago (obligatoria en
/// transferencia y tarjeta).
final class PaymentDraft {
  const PaymentDraft(this.method, this.amount, {this.receipt, this.receiptName = 'pago.jpg'});

  final PaymentMethod method;
  final int amount;
  final Uint8List? receipt;
  final String receiptName;
}

/// Pide cómo se cobra [due] (o una parte); `null` si se cerró.
Future<PaymentDraft?> askPayment(BuildContext context, {required int due}) => showDialog<PaymentDraft>(
  context: context,
  builder: (_) => _PaymentDialog(due: due),
);

class _PaymentDialog extends StatefulWidget {
  const _PaymentDialog({required this.due});

  final int due;

  @override
  State<_PaymentDialog> createState() => _PaymentDialogState();
}

class _PaymentDialogState extends State<_PaymentDialog> {
  var _method = PaymentMethod.cash;
  late final _amount = TextEditingController(text: '${widget.due}');
  Uint8List? _receipt;
  var _receiptName = 'pago.jpg';
  Map<String, String> _errors = const {};

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  Future<void> _pick(ImageSource source) async {
    final photo = await ImagePicker().pickImage(source: source, maxWidth: 2000, maxHeight: 2000, imageQuality: 85);
    if (photo == null) return;
    final bytes = await photo.readAsBytes();
    if (mounted) {
      setState(() {
        _receipt = bytes;
        _receiptName = photo.name;
      });
    }
  }

  void _submit() {
    final amount = int.tryParse(_amount.text) ?? 0;
    final errors = {
      if (amount <= 0 || amount > widget.due) 'amount': 'Va de \$1 a lo que falta: ${formatMoney(widget.due)}.',
      if (_method.needsReceipt && _receipt == null) 'receipt': 'Toma o elige la imagen del pago.',
    };
    if (errors.isNotEmpty) return setState(() => _errors = errors);
    Navigator.of(context)
        .pop(PaymentDraft(_method, amount, receipt: _method.needsReceipt ? _receipt : null, receiptName: _receiptName));
  }

  @override
  Widget build(BuildContext context) {
    final camera = ImagePicker().supportsImageSource(ImageSource.camera);
    final error = Theme.of(context).colorScheme.error;
    return AlertDialog(
      title: const Text('Cobrar'),
      content: SizedBox(
        width: 420,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            spacing: 12,
            children: [
              SegmentedButton<PaymentMethod>(
                segments: [
                  for (final method in [PaymentMethod.cash, PaymentMethod.transfer, PaymentMethod.card])
                    ButtonSegment(value: method, label: Text(method.label)),
                ],
                selected: {_method},
                onSelectionChanged: (s) => setState(() => _method = s.first),
              ),
              AppTextField(
                label: 'Valor (pesos)',
                controller: _amount,
                keyboardType: TextInputType.number,
                inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                error: _errors['amount'],
              ),
              if (_method.needsReceipt) ...[
                const Text('Imagen del pago: el pantallazo de la transferencia o una foto de la pantalla del cliente.'),
                if (_receipt case final bytes?)
                  ClipRRect(
                    borderRadius: BorderRadius.circular(8),
                    child: Image.memory(bytes, height: 160, fit: BoxFit.contain),
                  ),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    if (camera)
                      AppButton.outlined(
                        label: 'Tomar foto',
                        icon: Icons.photo_camera_outlined,
                        expand: false,
                        onPressed: () => _pick(ImageSource.camera),
                      ),
                    AppButton.outlined(
                      label: _receipt == null ? 'Elegir imagen' : 'Cambiar imagen',
                      icon: Icons.image_outlined,
                      expand: false,
                      onPressed: () => _pick(ImageSource.gallery),
                    ),
                  ],
                ),
                if (_errors['receipt'] case final message?) Text(message, style: TextStyle(color: error)),
              ],
            ],
          ),
        ),
      ),
      actions: [
        AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
        AppButton(label: 'Cobrar', expand: false, onPressed: _submit),
      ],
    );
  }
}

/// A nombre de quién va una venta: un cliente registrado o un nombre (vacío
/// = cliente de mostrador).
final class SaleCustomer {
  const SaleCustomer({this.userId, this.name = ''});

  final String? userId;
  final String name;
}

/// Pide el cliente de una venta nueva; `null` si se cerró.
Future<SaleCustomer?> askSaleCustomer(BuildContext context) =>
    showDialog<SaleCustomer>(context: context, builder: (_) => const _CustomerDialog());

class _CustomerDialog extends StatefulWidget {
  const _CustomerDialog();

  @override
  State<_CustomerDialog> createState() => _CustomerDialogState();
}

class _CustomerDialogState extends State<_CustomerDialog> {
  final _name = TextEditingController();
  List<Customer> _results = const [];

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _search(String query) async {
    if (query.trim().length < 2) return setState(() => _results = const []);
    try {
      final results = await AppDeps.of(context).agendaAdminApi.customers(query.trim());
      if (mounted && _name.text.trim() == query.trim()) setState(() => _results = results);
    } on Object {
      // Sin búsqueda se vende igual, a nombre de lo escrito.
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Nueva venta'),
    content: SizedBox(
      width: 420,
      height: 360,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 8,
        children: [
          TextField(
            controller: _name,
            autofocus: true,
            maxLength: 120,
            decoration: const InputDecoration(
              labelText: 'Cliente',
              hintText: 'Nombre, correo o teléfono; vacío = de mostrador',
            ),
            onChanged: _search,
          ),
          if (_results.isNotEmpty) const Text('Clientes registrados: la compra queda en su cuenta.'),
          Expanded(
            child: ListView(
              children: [
                for (final c in _results)
                  ListTile(
                    leading: const Icon(Icons.person_outline),
                    title: Text(c.name),
                    subtitle: Text(c.email.isEmpty ? c.phone : c.email),
                    onTap: () => Navigator.of(context).pop(SaleCustomer(userId: c.id, name: c.name)),
                  ),
              ],
            ),
          ),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
      AppButton(
        label: 'Empezar',
        expand: false,
        onPressed: () => Navigator.of(context).pop(SaleCustomer(name: _name.text.trim())),
      ),
    ],
  );
}
