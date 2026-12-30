import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import 'promotion_fields.dart';

/// Los códigos de descuento: cumpleaños, compensaciones, referidos...
class DiscountCodesPage extends StatefulWidget {
  const DiscountCodesPage({super.key});

  @override
  State<DiscountCodesPage> createState() => _DiscountCodesPageState();
}

class _DiscountCodesPageState extends State<DiscountCodesPage> {
  late Future<List<DiscountCode>> _codes = _load();

  Future<List<DiscountCode>> _load() => AppDeps.of(context).billingAdminApi.codes();

  void _reload() => setState(() {
    _codes = _load();
  });

  Future<void> _edit([DiscountCode? code]) async {
    await Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => DiscountCodeEditorPage(code: code)));
    _reload();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Códigos', showMenu: true),
    floatingActionButton: userCan(context, 'discount_codes.create')
        ? FloatingActionButton.extended(icon: const Icon(Icons.add), label: const Text('Nuevo'), onPressed: _edit)
        : null,
    body: FutureBuilder(
      future: _codes,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
        AsyncSnapshot(data: []) => const EmptyView(
          icon: Icons.confirmation_number_outlined,
          message: 'Todavía no hay códigos.',
        ),
        AsyncSnapshot(:final data?) => PageBody(
          spacing: 8,
          children: [
            for (final code in data)
              Card(
                margin: EdgeInsets.zero,
                child: ListTile(
                  title: Text(code.code),
                  subtitle: Text(
                    '${code.kind.describe(code.value, formatMoney)} · ${code.reason.label} · '
                    '${code.uses}${code.maxUses == null ? '' : ' de ${code.maxUses}'} usos',
                  ),
                  onTap: userCan(context, 'discount_codes.update') ? () => _edit(code) : null,
                ),
              ),
            const SizedBox(height: 64),
          ],
        ),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );
}

/// Crear o editar un código. Su uso se registra y se cuenta al aplicarlo.
class DiscountCodeEditorPage extends StatefulWidget {
  const DiscountCodeEditorPage({super.key, this.code});

  final DiscountCode? code;

  @override
  State<DiscountCodeEditorPage> createState() => _DiscountCodeEditorPageState();
}

class _DiscountCodeEditorPageState extends State<DiscountCodeEditorPage> {
  late final _saved = widget.code;
  late final _code = TextEditingController(text: _saved?.code);
  late final _value = TextEditingController(text: _saved == null ? '' : '${_saved.value}');
  late final _maxUses = TextEditingController(text: _saved?.maxUses?.toString());
  late final _perUser = TextEditingController(text: _saved?.maxUsesPerUser?.toString() ?? '1');
  late final _note = TextEditingController(text: _saved?.note);
  late var _kind = _saved?.kind ?? DiscountKind.percent;
  late var _reason = _saved?.reason ?? CodeReason.other;
  late var _serviceScope = _saved?.serviceScope ?? CodeScope.all;
  late var _services = _saved?.serviceIds ?? const <String>[];
  late var _productScope = _saved?.productScope ?? CodeScope.none;
  late var _products = _saved?.productIds ?? const <String>[];
  late DateTime? _start = _saved?.startsAt == null ? null : toLocal(_saved!.startsAt!);
  late DateTime? _end = _saved?.endsAt == null ? null : dayOfEnd(_saved!.endsAt!);
  late String? _userId = _saved?.userId;
  String _userName = '';
  Map<String, String> _fields = const {};
  String? _error;
  var _busy = false;

  BillingAdminApi get _api => AppDeps.of(context).billingAdminApi;

  @override
  void dispose() {
    for (final c in [_code, _value, _maxUses, _perUser, _note]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    final code = DiscountCode(
      code: _code.text.trim().toUpperCase(),
      kind: _kind,
      value: int.tryParse(_value.text) ?? 0,
      serviceScope: _serviceScope,
      serviceIds: _services,
      productScope: _productScope,
      productIds: _products,
      startsAt: _start == null ? null : startOfDay(_start!),
      endsAt: _end == null ? null : endOfDay(_end!),
      maxUses: int.tryParse(_maxUses.text),
      maxUsesPerUser: int.tryParse(_perUser.text),
      userId: _userId,
      reason: _reason,
      note: _note.text.trim(),
    );
    try {
      await _api.saveCode(code, id: _saved?.id);
      if (mounted) Navigator.of(context).pop();
    } on ApiException catch (e) {
      setState(() {
        _fields = e.fields;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : null;
      });
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _delete() async {
    if (!await confirm(
      context,
      title: 'Mandar a la papelera',
      message: 'El código ${_saved!.code} deja de servir. Las cuentas que ya lo usan lo conservan.',
      action: 'Mandar',
    )) {
      return;
    }
    try {
      await _api.deleteCode(_saved.id);
      if (mounted) Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    }
  }

  Future<void> _pickCustomer() async {
    final customer = await showDialog<Customer>(context: context, builder: (_) => const _CustomerDialog());
    if (customer != null) {
      setState(() {
        _userId = customer.id;
        _userName = customer.name;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final number = [FilteringTextInputFormatter.digitsOnly];
    return Scaffold(
      appBar: AppTopBar(title: _saved == null ? 'Nuevo código' : _saved.code),
      body: PageBody(
        spacing: 12,
        children: [
          AppTextField(label: 'Código', controller: _code, maxLength: 40, error: _fields['code']),
          DropdownButtonFormField<DiscountKind>(
            initialValue: _kind,
            decoration: InputDecoration(labelText: 'Tipo', errorText: _fields['kind']),
            items: [
              for (final k in [DiscountKind.percent, DiscountKind.amount])
                DropdownMenuItem(value: k, child: Text(k.label)),
            ],
            onChanged: (k) => setState(() => _kind = k ?? _kind),
          ),
          AppTextField(
            label: _kind == DiscountKind.percent ? 'Porcentaje' : 'Pesos de descuento',
            controller: _value,
            keyboardType: TextInputType.number,
            inputFormatters: number,
            error: _fields['value'],
          ),
          _ScopeField(
            label: 'Servicios',
            value: _serviceScope,
            onChanged: (scope) => setState(() => _serviceScope = scope),
          ),
          if (_serviceScope == CodeScope.some)
            ServicePicker(
              selected: _services,
              onChanged: (ids) => setState(() => _services = ids),
              error: _fields['service_ids'],
            ),
          _ScopeField(
            label: 'Productos',
            value: _productScope,
            error: _fields['product_scope'],
            onChanged: (scope) => setState(() => _productScope = scope),
          ),
          if (_productScope == CodeScope.some)
            ProductPicker(
              selected: _products,
              onChanged: (ids) => setState(() => _products = ids),
              error: _fields['product_ids'],
            ),
          DateButton(label: 'Desde', value: _start, clearable: true, onChanged: (d) => setState(() => _start = d)),
          DateButton(label: 'Hasta', value: _end, clearable: true, onChanged: (d) => setState(() => _end = d)),
          if (_fields['ends_at'] case final e?) Text(e, style: TextStyle(color: Theme.of(context).colorScheme.error)),
          AppTextField(
            label: 'Usos máximos en total',
            hint: 'Vacío = sin límite',
            controller: _maxUses,
            keyboardType: TextInputType.number,
            inputFormatters: number,
            error: _fields['max_uses'],
          ),
          AppTextField(
            label: 'Usos por cliente',
            hint: 'Vacío = sin límite',
            controller: _perUser,
            keyboardType: TextInputType.number,
            inputFormatters: number,
            error: _fields['max_uses_per_user'],
          ),
          Row(
            children: [
              Expanded(
                child: Text(
                  _userId == null
                      ? 'Para cualquier cliente'
                      : 'Solo para ${_userName.isEmpty ? 'el cliente asignado' : _userName}',
                ),
              ),
              if (_userId != null)
                AppButton.text(label: 'Quitar', onPressed: () => setState(() => _userId = null))
              else
                AppButton.text(label: 'Asignar a un cliente', onPressed: _pickCustomer),
            ],
          ),
          if (_fields['user_id'] case final e?) Text(e, style: TextStyle(color: Theme.of(context).colorScheme.error)),
          DropdownButtonFormField<CodeReason>(
            initialValue: _reason,
            decoration: InputDecoration(labelText: 'Motivo', errorText: _fields['reason']),
            items: [for (final r in CodeReason.values) DropdownMenuItem(value: r, child: Text(r.label))],
            onChanged: (r) => setState(() => _reason = r ?? _reason),
          ),
          AppTextField(label: 'Nota', hint: 'Opcional', controller: _note, maxLength: 300, error: _fields['note']),
          if (_error case final error?) MessageBanner(error),
          AppButton(label: 'Guardar', onPressed: _busy ? null : _save),
          if (_saved != null && userCan(context, 'discount_codes.delete'))
            AppButton.text(label: 'Mandar a la papelera', onPressed: _busy ? null : _delete),
          const SizedBox(height: 32),
        ],
      ),
    );
  }
}

/// Busca un cliente por nombre, correo o teléfono.
class _CustomerDialog extends StatefulWidget {
  const _CustomerDialog();

  @override
  State<_CustomerDialog> createState() => _CustomerDialogState();
}

class _CustomerDialogState extends State<_CustomerDialog> {
  List<Customer> _results = const [];

  Future<void> _search(String query) async {
    if (query.trim().length < 2) return;
    final results = await AppDeps.of(context).agendaAdminApi.customers(query.trim());
    if (mounted) setState(() => _results = results);
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Asignar a un cliente'),
    content: SizedBox(
      width: 420,
      height: 360,
      child: Column(
        children: [
          TextField(
            autofocus: true,
            decoration: const InputDecoration(prefixIcon: Icon(Icons.search), hintText: 'Nombre, correo o teléfono'),
            onChanged: _search,
          ),
          Expanded(
            child: ListView(
              children: [
                for (final c in _results)
                  ListTile(
                    title: Text(c.name),
                    subtitle: Text(c.email.isEmpty ? c.phone : c.email),
                    onTap: () => Navigator.of(context).pop(c),
                  ),
              ],
            ),
          ),
        ],
      ),
    ),
    actions: [AppButton.text(label: 'Volver', onPressed: () => Navigator.of(context).pop())],
  );
}

/// A qué servicios o productos aplica el código: todos, algunos o ninguno.
class _ScopeField extends StatelessWidget {
  const _ScopeField({required this.label, required this.value, required this.onChanged, this.error});

  final String label;
  final CodeScope value;
  final ValueChanged<CodeScope> onChanged;
  final String? error;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    spacing: 4,
    children: [
      Text('Aplica a los ${label.toLowerCase()}', style: Theme.of(context).textTheme.labelLarge),
      SegmentedButton<CodeScope>(
        segments: [for (final scope in CodeScope.values) ButtonSegment(value: scope, label: Text(scope.label))],
        selected: {value},
        onSelectionChanged: (selected) => onChanged(selected.first),
      ),
      if (error case final error?)
        Text(error, style: TextStyle(color: Theme.of(context).colorScheme.error, fontSize: 12)),
    ],
  );
}
