import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import 'suppliers_page.dart';

/// Elige un proveedor, o crea uno sin salir del formulario.
class SupplierField extends StatefulWidget {
  const SupplierField({super.key, required this.value, required this.onChanged, this.error});

  final String? value;
  final ValueChanged<String> onChanged;
  final String? error;

  @override
  State<SupplierField> createState() => _SupplierFieldState();
}

class _SupplierFieldState extends State<SupplierField> {
  List<Supplier>? _suppliers;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final suppliers = await AppDeps.of(context).storeAdminApi.suppliers();
      if (mounted) setState(() => _suppliers = suppliers);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorMessage(e));
    }
  }

  Future<void> _create() async {
    final created = await showDialog<Supplier>(context: context, builder: (_) => const SupplierDialog());
    if (created == null || !mounted) return;
    setState(() => _suppliers = [...?_suppliers, created]);
    widget.onChanged(created.id);
  }

  @override
  Widget build(BuildContext context) {
    final suppliers = _suppliers;
    if (_error case final error?) return Text(error);
    if (suppliers == null) return const LinearProgressIndicator();
    return Row(
      children: [
        Expanded(
          child: DropdownButtonFormField<String>(
            key: ValueKey((widget.value, suppliers.length)),
            isExpanded: true,
            initialValue: suppliers.any((s) => s.id == widget.value) ? widget.value : null,
            decoration: InputDecoration(labelText: 'Proveedor', errorText: widget.error),
            items: [for (final s in suppliers) DropdownMenuItem(value: s.id, child: Text(s.name))],
            onChanged: (id) {
              if (id != null) widget.onChanged(id);
            },
          ),
        ),
        if (userCan(context, 'suppliers.create'))
          IconButton(tooltip: 'Nuevo proveedor', icon: const Icon(Icons.add), onPressed: _create),
      ],
    );
  }
}
