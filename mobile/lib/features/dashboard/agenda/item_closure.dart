import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../core/deps.dart';

/// Lo que se cierra de un servicio: lo realizado y los ajustes con motivo.
final class ItemClosure {
  const ItemClosure(this.serviceId, this.extraIds, this.adjustments);

  final String serviceId;
  final List<String> extraIds;
  final List<Adjustment> adjustments;
}

/// Al terminar un servicio: si se hizo otro servicio u otros extras, y los
/// cargos o descuentos con su motivo. Se guarda lo pedido frente a lo cobrado.
class ItemClosureDialog extends StatefulWidget {
  const ItemClosureDialog({super.key, required this.item});

  final AppointmentItem item;

  @override
  State<ItemClosureDialog> createState() => _ItemClosureDialogState();
}

class _ItemClosureDialogState extends State<ItemClosureDialog> {
  late final Future<List<CatalogCard>> _services = AppDeps.of(context).catalogApi.services();
  late String _serviceId = widget.item.serviceId;
  late Future<ServiceDetail> _detail = _loadDetail();
  late Set<String> _extras = {for (final e in widget.item.extras) e.extraId};
  final _adjustments = <Adjustment>[];

  Future<ServiceDetail> _loadDetail() => AppDeps.of(context).catalogApi.service(_serviceId);

  Future<void> _addAdjustment() async {
    final adjustment = await showDialog<Adjustment>(context: context, builder: (_) => const _AdjustmentDialog());
    if (adjustment != null) setState(() => _adjustments.add(adjustment));
  }

  @override
  Widget build(BuildContext context) {
    final muted = Theme.of(context).textTheme.bodySmall
        ?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant);
    return AlertDialog(
      title: Text('Terminar ${widget.item.serviceName}'),
      content: SizedBox(
        width: 460,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            spacing: 12,
            children: [
              Text('Si hiciste algo distinto a lo pedido, cámbialo aquí: la cuenta cobra lo realizado.', style: muted),
              FutureBuilder(
                future: _services,
                builder: (context, snapshot) {
                  final services = snapshot.data;
                  if (services == null) return const LinearProgressIndicator();
                  return DropdownButtonFormField<String>(
                    initialValue: services.any((s) => s.id == _serviceId) ? _serviceId : null,
                    decoration: const InputDecoration(labelText: 'Servicio realizado'),
                    isExpanded: true,
                    items: [
                      for (final s in services)
                        DropdownMenuItem(value: s.id, child: Text('${s.name} · ${formatMoney(s.price)}')),
                    ],
                    onChanged: (id) {
                      if (id == null || id == _serviceId) return;
                      setState(() {
                        _serviceId = id;
                        _extras = {};
                        _detail = _loadDetail();
                      });
                    },
                  );
                },
              ),
              FutureBuilder(
                future: _detail,
                builder: (context, snapshot) {
                  final detail = snapshot.data;
                  if (detail == null) return const SizedBox.shrink();
                  if (detail.extras.isEmpty) return Text('Este servicio no tiene extras.', style: muted);
                  return Wrap(
                    spacing: 6,
                    runSpacing: 6,
                    children: [
                      for (final extra in detail.extras)
                        FilterChip(
                          label: Text('${extra.name} +${formatMoney(extra.price)}'),
                          selected: _extras.contains(extra.extraId),
                          onSelected: (on) => setState(() {
                            on ? _extras.add(extra.extraId) : _extras.remove(extra.extraId);
                          }),
                        ),
                    ],
                  );
                },
              ),
              for (final (i, a) in _adjustments.indexed)
                ListTile(
                  contentPadding: EdgeInsets.zero,
                  title: Text(a.description),
                  subtitle: Text(a.reason),
                  trailing: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text('${a.discount ? '−' : '+'}${formatMoney(a.amount)}'),
                      IconButton(
                        tooltip: 'Quitar',
                        icon: const Icon(Icons.close, size: 18),
                        onPressed: () => setState(() => _adjustments.removeAt(i)),
                      ),
                    ],
                  ),
                ),
              Align(
                alignment: Alignment.centerLeft,
                child: AppButton.text(label: 'Agregar cargo o descuento', icon: Icons.add, onPressed: _addAdjustment),
              ),
            ],
          ),
        ),
      ),
      actions: [
        AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
        AppButton(
          label: 'Terminar',
          expand: false,
          onPressed: () => Navigator.of(context).pop(ItemClosure(_serviceId, _extras.toList(), List.of(_adjustments))),
        ),
      ],
    );
  }
}

class _AdjustmentDialog extends StatefulWidget {
  const _AdjustmentDialog();

  @override
  State<_AdjustmentDialog> createState() => _AdjustmentDialogState();
}

class _AdjustmentDialogState extends State<_AdjustmentDialog> {
  var _discount = false;
  final _description = TextEditingController();
  final _amount = TextEditingController();
  final _reason = TextEditingController();
  Map<String, String> _errors = const {};

  @override
  void dispose() {
    _description.dispose();
    _amount.dispose();
    _reason.dispose();
    super.dispose();
  }

  void _submit() {
    final amount = int.tryParse(_amount.text) ?? 0;
    final errors = {
      if (_description.text.trim().isEmpty) 'description': 'Escribe el concepto.',
      if (amount <= 0) 'amount': 'Escribe el valor.',
      if (_reason.text.trim().isEmpty) 'reason': 'El motivo es obligatorio.',
    };
    if (errors.isNotEmpty) return setState(() => _errors = errors);
    Navigator.of(context)
        .pop(Adjustment(discount: _discount, description: _description.text, amount: amount, reason: _reason.text));
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Cargo o descuento'),
    content: SizedBox(
      width: 400,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          SegmentedButton<bool>(
            segments: const [
              ButtonSegment(value: false, label: Text('Cargo')),
              ButtonSegment(value: true, label: Text('Descuento')),
            ],
            selected: {_discount},
            onSelectionChanged: (s) => setState(() => _discount = s.first),
          ),
          AppTextField(label: 'Concepto', controller: _description, maxLength: 160, error: _errors['description']),
          AppTextField(
            label: 'Valor (pesos)',
            controller: _amount,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
            error: _errors['amount'],
          ),
          AppTextField(label: 'Motivo', controller: _reason, maxLength: 300, error: _errors['reason']),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Agregar', expand: false, onPressed: _submit),
    ],
  );
}

/// El código de regalo opcional al cancelar como local; `null` = sin regalo.
class GiftDialog extends StatefulWidget {
  const GiftDialog({super.key});

  @override
  State<GiftDialog> createState() => _GiftDialogState();
}

class _GiftDialogState extends State<GiftDialog> {
  var _kind = DiscountKind.percent;
  final _value = TextEditingController(text: '15');
  final _days = TextEditingController(text: '60');

  @override
  void dispose() {
    _value.dispose();
    _days.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('¿Le regalas un código?'),
    content: SizedBox(
      width: 400,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          const Text('Un código personal para su próximo servicio. Va con el aviso de la cancelación.'),
          SegmentedButton<DiscountKind>(
            segments: const [
              ButtonSegment(value: DiscountKind.percent, label: Text('Porcentaje')),
              ButtonSegment(value: DiscountKind.amount, label: Text('Pesos')),
            ],
            selected: {_kind},
            onSelectionChanged: (s) => setState(() => _kind = s.first),
          ),
          AppTextField(
            label: _kind == DiscountKind.percent ? 'Porcentaje' : 'Pesos de descuento',
            controller: _value,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
          ),
          AppTextField(
            label: 'Días para usarlo',
            controller: _days,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
          ),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Sin regalo', onPressed: () => Navigator.of(context).pop(const _NoGift())),
      AppButton(
        label: 'Regalar',
        expand: false,
        onPressed: () => Navigator.of(context).pop(
          CompensationGift(kind: _kind, value: int.tryParse(_value.text) ?? 0, days: int.tryParse(_days.text) ?? 60),
        ),
      ),
    ],
  );
}

/// Pregunta por el regalo: (cancelado, regalo). Cerrar el diálogo cancela.
Future<(bool, CompensationGift?)> askGift(BuildContext context) async {
  final result = await showDialog<Object>(context: context, builder: (_) => const GiftDialog());
  return switch (result) {
    final CompensationGift gift => (false, gift),
    _NoGift() => (false, null),
    _ => (true, null),
  };
}

final class _NoGift {
  const _NoGift();
}
