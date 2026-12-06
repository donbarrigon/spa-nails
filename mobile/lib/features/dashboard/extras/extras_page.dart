import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/status_chip.dart';
import '../../../core/bloc/bloc_provider.dart';
import '../../../core/bloc/bloc_widgets.dart';
import '../../../core/deps.dart';
import '../../auth/session/session_bloc.dart';
import '../widgets/dashboard_views.dart';
import 'extras_bloc.dart';

/// Extras del catálogo. El precio y la duración son sugeridos: cada servicio
/// pone los suyos al ofrecerlo.
class ExtrasPage extends StatelessWidget {
  const ExtrasPage({super.key});

  @override
  Widget build(BuildContext context) =>
      BlocProvider(create: () => ExtrasBloc(AppDeps.of(context).catalogAdminApi), child: const _ExtrasView());
}

class _ExtrasView extends StatelessWidget {
  const _ExtrasView();

  // Con cada cambio de la sesión: los permisos pueden cambiar al actualizarla.
  @override
  Widget build(BuildContext context) =>
      BlocBuilder<SessionState>(bloc: BlocProvider.of<SessionBloc>(context), builder: (context, _) => _build(context));

  Widget _build(BuildContext context) {
    final bloc = BlocProvider.of<ExtrasBloc>(context);
    final canCreate = userCan(context, 'extras.create');
    final canUpdate = userCan(context, 'extras.update');
    final canDelete = userCan(context, 'extras.delete');

    Future<void> edit([Extra? extra]) async {
      final saved = await showDialog<bool>(
        context: context,
        builder: (_) => ExtraDialog(extra: extra),
      );
      if (saved ?? false) bloc.add(const ExtrasRequested());
    }

    return Scaffold(
      appBar: AppTopBar(title: 'Extras', showMenu: true),
      floatingActionButton: canCreate
          ? FloatingActionButton.extended(
              icon: const Icon(Icons.add),
              label: const Text('Nuevo extra'),
              onPressed: edit,
            )
          : null,
      body: BlocListener<ExtrasState>(
        bloc: bloc,
        listener: (context, state) {
          if (state case ExtrasLoaded(:final notice?)) showMessage(context, notice);
        },
        child: BlocBuilder<ExtrasState>(
          bloc: bloc,
          builder: (context, state) => switch (state) {
            ExtrasLoading() => const Center(child: CircularProgressIndicator()),
            ExtrasFailed(:final message) => FailureView(
              message: message,
              onRetry: () => bloc.add(const ExtrasRequested()),
            ),
            ExtrasLoaded(extras: []) => const EmptyView(
              icon: Icons.add_circle_outline,
              message: 'Todavía no hay extras.',
            ),
            ExtrasLoaded(:final extras, :final error) => ListView(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 96),
              children: [
                if (error != null) Padding(padding: const EdgeInsets.only(bottom: 8), child: MessageBanner(error)),
                for (final extra in extras)
                  Card(
                    margin: const EdgeInsets.symmetric(vertical: 4),
                    child: ListTile(
                      title: Text(extra.name),
                      subtitle: Text(
                        '${extra.category} · ${formatMoney(extra.suggestedPrice)} · '
                        '${formatDuration(extra.suggestedDurationMin)}',
                      ),
                      onTap: canUpdate ? () => edit(extra) : null,
                      trailing: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          extra.active
                              ? const StatusChip(label: 'Activo', tone: StatusTone.success)
                              : const StatusChip(label: 'Inactivo', tone: StatusTone.neutral),
                          if (canDelete)
                            IconButton(
                              tooltip: 'Eliminar ${extra.name}',
                              icon: const Icon(Icons.delete_outline),
                              onPressed: () async {
                                if (await confirm(
                                  context,
                                  title: 'Eliminar extra',
                                  message: 'Los servicios que lo ofrecen dejan de mostrarlo. Va a la papelera.',
                                  action: 'Eliminar',
                                )) {
                                  bloc.add(ExtraDeleted(extra));
                                }
                              },
                            ),
                        ],
                      ),
                    ),
                  ),
              ],
            ),
          },
        ),
      ),
    );
  }
}

/// Crea un extra, o edita [extra]. Cierra con `true` si guardó.
class ExtraDialog extends StatefulWidget {
  const ExtraDialog({super.key, this.extra});

  final Extra? extra;

  @override
  State<ExtraDialog> createState() => _ExtraDialogState();
}

class _ExtraDialogState extends State<ExtraDialog> {
  late final _name = TextEditingController(text: widget.extra?.name);
  late final _description = TextEditingController(text: widget.extra?.description);
  late final _category = TextEditingController(text: widget.extra?.category);
  late final _price = TextEditingController(text: '${widget.extra?.suggestedPrice ?? 0}');
  late final _duration = TextEditingController(text: '${widget.extra?.suggestedDurationMin ?? 0}');
  late var _active = widget.extra?.active ?? true;
  var _saving = false;
  String? _error;
  Map<String, String> _fields = const {};

  @override
  void dispose() {
    for (final controller in [_name, _description, _category, _price, _duration]) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _save() async {
    final api = AppDeps.of(context).catalogAdminApi;
    final extra = Extra(
      id: widget.extra?.id ?? '',
      name: _name.text.trim(),
      description: _description.text.trim(),
      category: _category.text.trim(),
      suggestedPrice: int.tryParse(_price.text.trim()) ?? 0,
      suggestedDurationMin: int.tryParse(_duration.text.trim()) ?? 0,
      active: _active,
    );
    setState(() => _saving = true);
    try {
      await (widget.extra == null ? api.createExtra(extra) : api.updateExtra(extra));
      if (mounted) Navigator.of(context).pop(true);
    } on ApiException catch (e) {
      setState(() {
        _saving = false;
        _error = ApiErrors.of(e);
        _fields = e.fields;
      });
    } on Object catch (e) {
      setState(() {
        _saving = false;
        _error = errorMessage(e);
      });
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.extra == null ? 'Nuevo extra' : 'Editar extra'),
    scrollable: true,
    content: SizedBox(
      width: 400,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 14,
        children: [
          AppTextField(label: 'Nombre', controller: _name, maxLength: 60, error: _fields['name']),
          AppTextField(
            label: 'Descripción',
            controller: _description,
            maxLength: 300,
            hint: 'Opcional',
            error: _fields['description'],
          ),
          AppTextField(
            label: 'Categoría',
            controller: _category,
            maxLength: 40,
            helper: 'Ej. Decoración, Tratamiento',
            error: _fields['category'],
          ),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 12,
            children: [
              Expanded(
                child: AppTextField(
                  label: 'Precio sugerido',
                  controller: _price,
                  keyboardType: TextInputType.number,
                  inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                  error: _fields['suggested_price'],
                ),
              ),
              Expanded(
                child: AppTextField(
                  label: 'Minutos sugeridos',
                  controller: _duration,
                  keyboardType: TextInputType.number,
                  inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                  error: _fields['suggested_duration_min'],
                ),
              ),
            ],
          ),
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Activo'),
            value: _active,
            onChanged: (value) => setState(() => _active = value),
          ),
          if (_error case final error?) MessageBanner(error),
        ],
      ),
    ),
    actions: [
      AppButton.text(label: 'Cancelar', onPressed: _saving ? null : () => Navigator.of(context).pop(false)),
      AppButton(label: 'Guardar', expand: false, loading: _saving, onPressed: _save),
    ],
  );
}
