import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';

/// A quién se le compran los productos.
class SuppliersPage extends StatefulWidget {
  const SuppliersPage({super.key});

  @override
  State<SuppliersPage> createState() => _SuppliersPageState();
}

class _SuppliersPageState extends State<SuppliersPage> {
  late Future<List<Supplier>> _suppliers = _load();

  Future<List<Supplier>> _load() => AppDeps.of(context).storeAdminApi.suppliers();

  void _reload() => setState(() {
    _suppliers = _load();
  });

  Future<void> _edit([Supplier? supplier]) async {
    final saved = await showDialog<Supplier>(
      context: context,
      builder: (_) => SupplierDialog(supplier: supplier),
    );
    if (saved != null && mounted) _reload();
  }

  Future<void> _delete(Supplier supplier) async {
    if (!await confirm(
      context,
      title: 'Mandar a la papelera',
      message: 'Las compras a "${supplier.name}" se conservan.',
      action: 'Mandar',
    )) {
      return;
    }
    if (!mounted) return;
    try {
      await AppDeps.of(context).storeAdminApi.deleteSupplier(supplier.id);
      if (mounted) _reload();
    } on Object catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Proveedores', showMenu: true),
    floatingActionButton: userCan(context, 'suppliers.create')
        ? FloatingActionButton.extended(
            icon: const Icon(Icons.add),
            label: const Text('Nuevo proveedor'),
            onPressed: _edit,
          )
        : null,
    body: FutureBuilder(
      future: _suppliers,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
        AsyncSnapshot(data: []) => const EmptyView(
          icon: Icons.local_shipping_outlined,
          message: 'Todavía no hay proveedores.',
        ),
        AsyncSnapshot(:final data?) => PageBody(
          spacing: 8,
          children: [
            for (final supplier in data)
              Card(
                margin: EdgeInsets.zero,
                child: ListTile(
                  title: Text(supplier.name),
                  subtitle: Text(
                    [supplier.taxId, supplier.phone, supplier.email].where((s) => s.isNotEmpty).join(' · '),
                  ),
                  onTap: userCan(context, 'suppliers.update') ? () => _edit(supplier) : null,
                  trailing: userCan(context, 'suppliers.delete')
                      ? IconButton(
                          tooltip: 'Mandar a la papelera',
                          icon: const Icon(Icons.delete_outline),
                          onPressed: () => _delete(supplier),
                        )
                      : null,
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

/// Crear o editar un proveedor; responde el proveedor guardado.
class SupplierDialog extends StatefulWidget {
  const SupplierDialog({super.key, this.supplier});

  final Supplier? supplier;

  @override
  State<SupplierDialog> createState() => _SupplierDialogState();
}

class _SupplierDialogState extends State<SupplierDialog> {
  late final _name = TextEditingController(text: widget.supplier?.name);
  late final _taxId = TextEditingController(text: widget.supplier?.taxId);
  late final _phone = TextEditingController(text: widget.supplier?.phone);
  late final _email = TextEditingController(text: widget.supplier?.email);
  late final _note = TextEditingController(text: widget.supplier?.note);
  Map<String, String> _fields = const {};
  String? _error;
  var _busy = false;

  @override
  void dispose() {
    for (final controller in [_name, _taxId, _phone, _email, _note]) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => _busy = true);
    try {
      final saved = await AppDeps.of(context).storeAdminApi.saveSupplier(
        Supplier(
          name: _name.text.trim(),
          taxId: _taxId.text.trim(),
          phone: _phone.text.trim(),
          email: _email.text.trim(),
          note: _note.text.trim(),
        ),
        id: widget.supplier?.id,
      );
      if (mounted) Navigator.of(context).pop(saved);
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _fields = e.fields;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : null;
      });
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.supplier == null ? 'Nuevo proveedor' : 'Editar proveedor'),
    content: SingleChildScrollView(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          AppTextField(label: 'Nombre', controller: _name, maxLength: 120, error: _fields['name']),
          AppTextField(label: 'NIT o cédula', controller: _taxId, maxLength: 30, error: _fields['tax_id']),
          AppTextField(
            label: 'Teléfono',
            controller: _phone,
            maxLength: 30,
            keyboardType: TextInputType.phone,
            error: _fields['phone'],
          ),
          AppTextField(
            label: 'Correo',
            controller: _email,
            maxLength: 120,
            keyboardType: TextInputType.emailAddress,
            error: _fields['email'],
          ),
          AppTextField(label: 'Nota', controller: _note, maxLength: 1000, error: _fields['note']),
          if (_error case final error?) MessageBanner(error),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop()),
      AppButton(label: 'Guardar', expand: false, loading: _busy, onPressed: _save),
    ],
  );
}
