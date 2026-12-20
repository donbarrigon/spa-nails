import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/deps.dart';
import '../../../core/format.dart';
import '../widgets/dashboard_views.dart';
import '../widgets/quantity_dialog.dart';

class InternalOrderChip extends StatelessWidget {
  const InternalOrderChip({super.key, required this.status});

  final InternalOrderStatus status;

  @override
  Widget build(BuildContext context) => StatusChip(
    label: status.label,
    tone: switch (status) {
      InternalOrderStatus.requested || InternalOrderStatus.approved => StatusTone.warning,
      InternalOrderStatus.rejected => StatusTone.error,
      InternalOrderStatus.delivered => StatusTone.success,
    },
  );
}

/// Un pedido interno. El encargado cambia cantidades, lo aprueba o rechaza,
/// lo entrega y recibe lo que vuelve sin abrir.
class InternalOrderPage extends StatefulWidget {
  const InternalOrderPage({super.key, required this.order});

  final InternalOrder order;

  @override
  State<InternalOrderPage> createState() => _InternalOrderPageState();
}

class _InternalOrderPageState extends State<InternalOrderPage> {
  late InternalOrder _order = widget.order;
  late Map<String, int> _quantities = _initial();
  String? _error;
  var _busy = false;

  StoreAdminApi get _api => AppDeps.of(context).storeAdminApi;

  /// Lo aprobado; si no se ha aprobado, lo que se pidió.
  Map<String, int> _initial() => {
    for (final line in _order.lines)
      line.variantId: _order.status == InternalOrderStatus.approved ? line.quantity : line.requested,
  };

  /// Cambió una cantidad que ya estaba aprobada: hay que guardarla antes de
  /// entregar.
  bool get _changed =>
      _order.status == InternalOrderStatus.approved &&
      _order.lines.any((line) => _quantities[line.variantId] != line.quantity);

  Future<void> _run(Future<InternalOrder> Function() action, String done) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final saved = await action();
      if (!mounted) return;
      setState(() {
        _order = saved;
        _quantities = _initial();
      });
      showMessage(context, done);
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.fields.isEmpty ? ApiErrors.of(e) : e.fields.values.first);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _edit(InternalLine line) async {
    final value = await askQuantity(
      context,
      title: line.description,
      quantity: _quantities[line.variantId] ?? 0,
      min: 0,
    );
    if (value != null && mounted) setState(() => _quantities[line.variantId] = value);
  }

  Future<void> _return(InternalLine line) async {
    final left = line.quantity - line.returned;
    final value = await askQuantity(context, title: 'Devolver ${line.description}', quantity: left, max: left);
    if (value == null || !mounted) return;
    await _run(() => _api.returnSupplies(_order.id, line.variantId, value), 'Volvió a la tienda.');
  }

  Future<void> _reject() async {
    final note = await showDialog<String>(context: context, builder: (_) => const _RejectDialog());
    if (note == null || !mounted) return;
    await _run(() => _api.rejectInternalOrder(_order.id, note), 'Rechazamos el pedido.');
  }

  Future<void> _cancel() async {
    if (!await confirm(
      context,
      title: 'Cancelar pedido',
      message: 'El pedido va a la papelera.',
      action: 'Cancelar pedido',
    )) {
      return;
    }
    if (!mounted) return;
    try {
      await _api.cancelInternalOrder(_order.id);
      if (mounted) Navigator.of(context).pop();
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = ApiErrors.of(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final order = _order;
    final manages = userCan(context, 'internal_orders.update');
    final approved = order.status == InternalOrderStatus.approved;
    final canCancel =
        order.pending && (order.requestedBy == currentUser(context)?.id || userCan(context, 'internal_orders.delete'));
    final none = _quantities.values.every((quantity) => quantity == 0);
    return Scaffold(
      appBar: AppTopBar(title: 'Pedido ${order.id}'),
      body: PageBody(
        spacing: 12,
        children: [
          Align(
            alignment: Alignment.centerLeft,
            child: InternalOrderChip(status: order.status),
          ),
          Text('Lo pidió ${order.requesterName} el ${formatDate(order.createdAt)}.'),
          if (order.note.isNotEmpty) Text('Nota: ${order.note}'),
          if (order.decisionNote.isNotEmpty) Text('Respuesta: ${order.decisionNote}'),
          if (order.deliveredAt case final at?)
            Text(
              [
                'Se entregó el ${formatDate(at)}.',
                if (order.cost case final cost?) 'Gasto: ${formatMoney(cost)}.',
              ].join(' '),
            ),
          if (manages && order.pending) const Text('Toca un producto para cambiar la cantidad.'),
          for (final line in order.lines) _line(line, manages: manages),
          if (_error case final error?) MessageBanner(error),
          if (manages && order.pending) ...[
            if (approved && !_changed)
              AppButton(
                label: 'Entregar',
                onPressed: _busy
                    ? null
                    : () => _run(() => _api.deliverInternalOrder(order.id), 'Entregamos el pedido.'),
              )
            else
              AppButton(
                label: approved ? 'Guardar cantidades' : 'Aprobar',
                onPressed: _busy || none
                    ? null
                    : () => _run(() => _api.approveInternalOrder(order.id, _quantities), 'Aprobamos el pedido.'),
              ),
            if (order.status != InternalOrderStatus.rejected)
              AppButton.outlined(label: 'Rechazar', onPressed: _busy ? null : _reject),
          ],
          if (canCancel) AppButton.text(label: 'Cancelar pedido', onPressed: _busy ? null : _cancel),
          const SizedBox(height: 32),
        ],
      ),
    );
  }

  Widget _line(InternalLine line, {required bool manages}) {
    final pending = _order.pending;
    final quantity = _quantities[line.variantId] ?? 0;
    return Card(
      margin: EdgeInsets.zero,
      child: ListTile(
        title: Text(line.description),
        subtitle: Text(
          [
            'Pidió ${line.requested}',
            if (!pending)
              'se entregaron ${line.quantity}'
            else if (manages)
              'se aprueban $quantity'
            else if (_order.status == InternalOrderStatus.approved)
              'aprobaron ${line.quantity}',
            if (pending && manages) 'hay ${line.stockStore} en la tienda',
            if (line.returned > 0) 'volvieron ${line.returned}',
          ].join(' · '),
        ),
        onTap: manages && pending && !_busy ? () => _edit(line) : null,
        trailing: !pending && manages && line.quantity > line.returned
            ? AppButton.text(label: 'Devolver', onPressed: _busy ? null : () => _return(line))
            : pending && manages && quantity > line.stockStore
            ? const StatusChip(label: 'No alcanza', tone: StatusTone.warning)
            : null,
      ),
    );
  }
}

class _RejectDialog extends StatefulWidget {
  const _RejectDialog();

  @override
  State<_RejectDialog> createState() => _RejectDialogState();
}

class _RejectDialogState extends State<_RejectDialog> {
  final _note = TextEditingController();
  String? _error;

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  void _save() {
    final note = _note.text.trim();
    note.isEmpty ? setState(() => _error = 'Di por qué se rechaza.') : Navigator.of(context).pop(note);
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Rechazar pedido'),
    content: AppTextField(label: 'Motivo', controller: _note, autofocus: true, maxLength: 1000, error: _error),
    actions: [
      AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Rechazar', expand: false, onPressed: _save),
    ],
  );
}
