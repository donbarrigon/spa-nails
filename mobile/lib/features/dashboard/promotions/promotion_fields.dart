import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../core/deps.dart';

/// Elige servicios del catálogo con chips. Vacío y [emptyLabel] = todos.
class ServicePicker extends StatefulWidget {
  const ServicePicker({super.key, required this.selected, required this.onChanged, this.emptyLabel, this.error});

  final List<String> selected;
  final ValueChanged<List<String>> onChanged;
  final String? emptyLabel;
  final String? error;

  @override
  State<ServicePicker> createState() => _ServicePickerState();
}

class _ServicePickerState extends State<ServicePicker> {
  late final Future<List<Service>> _services = AppDeps.of(context).catalogAdminApi.services();

  @override
  Widget build(BuildContext context) => FutureBuilder(
    future: _services,
    builder: (context, snapshot) {
      final services = snapshot.data;
      if (services == null) return const LinearProgressIndicator();
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 4,
        children: [
          Text(
            widget.selected.isEmpty && widget.emptyLabel != null ? 'Servicios: ${widget.emptyLabel}' : 'Servicios',
            style: Theme.of(context).textTheme.labelLarge,
          ),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final service in services)
                FilterChip(
                  label: Text(service.draft.name),
                  selected: widget.selected.contains(service.id),
                  onSelected: (on) => widget.onChanged([
                    for (final id in widget.selected)
                      if (id != service.id) id,
                    if (on) service.id,
                  ]),
                ),
            ],
          ),
          if (widget.error case final error?)
            Text(error, style: TextStyle(color: Theme.of(context).colorScheme.error, fontSize: 12)),
        ],
      );
    },
  );
}

/// Elige productos de venta, como [ServicePicker] con los servicios.
class ProductPicker extends StatefulWidget {
  const ProductPicker({super.key, required this.selected, required this.onChanged, this.error});

  final List<String> selected;
  final ValueChanged<List<String>> onChanged;
  final String? error;

  @override
  State<ProductPicker> createState() => _ProductPickerState();
}

class _ProductPickerState extends State<ProductPicker> {
  late final Future<List<Product>> _products = AppDeps.of(context).storeAdminApi.products();

  @override
  Widget build(BuildContext context) => FutureBuilder(
    future: _products,
    builder: (context, snapshot) {
      if (snapshot.hasError) return const Text('No pudimos cargar los productos.');
      final all = snapshot.data;
      if (all == null) return const LinearProgressIndicator();
      final products = [
        for (final product in all)
          if (product.forSale) product,
      ];
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 4,
        children: [
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final product in products)
                FilterChip(
                  label: Text(product.name),
                  selected: widget.selected.contains(product.id),
                  onSelected: (on) => widget.onChanged([
                    for (final id in widget.selected)
                      if (id != product.id) id,
                    if (on) product.id,
                  ]),
                ),
            ],
          ),
          if (widget.error case final error?)
            Text(error, style: TextStyle(color: Theme.of(context).colorScheme.error, fontSize: 12)),
        ],
      );
    },
  );
}

/// Un botón que muestra y elige una fecha (y opcionalmente la borra).
class DateButton extends StatelessWidget {
  const DateButton({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
    this.clearable = false,
  });

  final String label;
  final DateTime? value;
  final ValueChanged<DateTime?> onChanged;
  final bool clearable;

  @override
  Widget build(BuildContext context) => Row(
    children: [
      Expanded(
        child: OutlinedButton.icon(
          icon: const Icon(Icons.calendar_today_outlined),
          label: Text(value == null ? label : '$label: ${formatLongDay(value!, utc: false)}'),
          onPressed: () async {
            final now = DateTime.now();
            final picked = await showDatePicker(
              context: context,
              initialDate: value ?? now,
              firstDate: DateTime(now.year - 1),
              lastDate: DateTime(now.year + 3),
            );
            if (picked != null) onChanged(picked);
          },
        ),
      ),
      if (clearable && value != null)
        IconButton(tooltip: 'Quitar', icon: const Icon(Icons.close), onPressed: () => onChanged(null)),
    ],
  );
}

/// El inicio del día [day] (fecha de pared del local) en UTC.
DateTime startOfDay(DateTime day) => fromLocal(DateTime(day.year, day.month, day.day));

/// El final del día [day]: el inicio del día siguiente.
DateTime endOfDay(DateTime day) => fromLocal(DateTime(day.year, day.month, day.day + 1));

/// El día de pared de una fecha UTC que es el final de un día.
DateTime dayOfEnd(DateTime utc) => toLocal(utc.subtract(const Duration(seconds: 1)));
