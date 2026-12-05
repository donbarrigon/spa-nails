import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/bloc/bloc_provider.dart';
import '../../../core/bloc/bloc_widgets.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import 'card_colors.dart';
import 'catalog_page.dart' show serviceStatus;
import 'section_draft.dart';
import 'service_editor_bloc.dart';
import 'service_preview_page.dart';

/// Editor del borrador de un servicio: campos fijos, tarjeta, extras y
/// secciones. Guardar no cambia lo que ven los clientes hasta publicar.
/// Sin [serviceId] crea uno nuevo con las [sections] de la plantilla.
/// Devuelve `true` al cerrar si algo cambió.
class ServiceEditorPage extends StatelessWidget {
  const ServiceEditorPage({super.key, this.serviceId, this.sections});

  final String? serviceId;
  final List<Section>? sections;

  @override
  Widget build(BuildContext context) => BlocProvider(
    create: () => ServiceEditorBloc(
      AppDeps.of(context).catalogApi,
      serviceId: serviceId,
      canViewExtras: userCan(context, 'extras.viewAny'),
    ),
    child: _EditorView(sections: sections ?? const []),
  );
}

class _EditorView extends StatefulWidget {
  const _EditorView({required this.sections});

  final List<Section> sections;

  @override
  State<_EditorView> createState() => _EditorViewState();
}

class _EditorViewState extends State<_EditorView> {
  final _name = TextEditingController();
  final _short = TextEditingController();
  final _price = TextEditingController();
  final _duration = TextEditingController(text: '60');
  final _category = TextEditingController();
  var _background = CardBackground.rose;
  CardBadge? _badge;
  var _featured = false;
  var _active = true;
  final _extras = <String, _ExtraDraft>{};

  /// Extras que tenía el servicio y no están en la lista (sin permiso para
  /// verlos, o ya borrados): se guardan como estaban.
  var _hiddenExtras = <ServiceExtra>[];
  final _sections = <SectionDraft>[];

  var _initialized = false;
  var _changed = false;

  ServiceEditorBloc get _bloc => BlocProvider.of<ServiceEditorBloc>(context);

  /// Llena el formulario la primera vez que llegan los datos.
  void _fill(EditorReady state) {
    if (_initialized) return;
    _initialized = true;

    final content = state.service?.draft ?? ServiceContent(sections: widget.sections);
    if (state.service != null) {
      _name.text = content.name;
      _short.text = content.shortDescription;
      _price.text = '${content.price}';
      _duration.text = '${content.durationMin}';
      _category.text = content.category;
    }
    _background = content.card.background;
    _badge = content.card.badge;
    _featured = content.card.featured;
    _active = content.active;
    for (final extra in state.extras) {
      final offered = content.extras.where((e) => e.extraId == extra.id).firstOrNull;
      _extras[extra.id] = _ExtraDraft(extra, offered);
    }
    _hiddenExtras = [...content.extras.where((e) => !_extras.containsKey(e.extraId))];
    _sections.addAll([
      for (final section in content.sections)
        if (section.type != SectionType.gallery) SectionDraft(section),
    ]);
  }

  ServiceContent _content() => ServiceContent(
    name: _name.text.trim(),
    shortDescription: _short.text.trim(),
    price: int.tryParse(_price.text.trim()) ?? 0,
    durationMin: int.tryParse(_duration.text.trim()) ?? 0,
    category: _category.text.trim(),
    card: ServiceCard(background: _background, badge: _badge, featured: _featured),
    extras: [..._included.map((e) => e.toServiceExtra()), ..._hiddenExtras],
    sections: [for (final section in _sections) section.toSection()],
    active: _active,
  );

  Iterable<_ExtraDraft> get _included => _extras.values.where((e) => e.included);

  @override
  void dispose() {
    for (final controller in [_name, _short, _price, _duration, _category]) {
      controller.dispose();
    }
    for (final extra in _extras.values) {
      extra.dispose();
    }
    for (final section in _sections) {
      section.dispose();
    }
    super.dispose();
  }

  void _onState(BuildContext context, EditorState state) {
    if (state case EditorReady(:final notice?)) {
      _changed = true;
      showMessage(context, notice);
      if (state.deleted) Navigator.of(context).pop(true);
    }
  }

  @override
  Widget build(BuildContext context) => PopScope(
    canPop: false,
    onPopInvokedWithResult: (didPop, _) {
      if (!didPop) Navigator.of(context).pop(_changed);
    },
    child: BlocListener<EditorState>(
      bloc: _bloc,
      listener: _onState,
      child: BlocBuilder<EditorState>(
        bloc: _bloc,
        builder: (context, state) => switch (state) {
          EditorLoading() => const Scaffold(body: Center(child: CircularProgressIndicator())),
          EditorFailed(:final message) => Scaffold(
            appBar: const AppTopBar(title: 'Servicio'),
            body: FailureView(message: message, onRetry: () => _bloc.add(const EditorStarted())),
          ),
          EditorReady() => _form(context, (state..let(_fill))),
        },
      ),
    ),
  );

  Widget _form(BuildContext context, EditorReady state) {
    final service = state.service;
    final fields = state.fields;
    final canSave = service == null ? userCan(context, 'services.create') : userCan(context, 'services.update');
    final canPublish = service != null && userCan(context, 'services.publish');
    final canDelete = service != null && userCan(context, 'services.delete');
    final categories = {for (final other in state.others) other.draft.category}.where((c) => c.isNotEmpty).toList()
      ..sort();

    return Scaffold(
      appBar: AppTopBar(
        title: service == null ? 'Nuevo servicio' : 'Editar servicio',
        actions: [
          if (service != null)
            IconButton(
              tooltip: 'Vista previa del borrador',
              icon: const Icon(Icons.visibility_outlined),
              onPressed: () =>
                  Navigator.of(context)
                      .push(MaterialPageRoute<void>(builder: (_) => ServicePreviewPage(serviceId: service.id))),
            ),
          if (canPublish || canDelete)
            PopupMenuButton<EditorEvent>(
              enabled: !state.busy,
              onSelected: (event) async {
                if (event is EditorDeleted &&
                    !await confirm(
                      context,
                      title: 'Eliminar servicio',
                      message: 'Sale del catálogo y va a la papelera. Desde ahí se puede recuperar.',
                      action: 'Eliminar',
                    )) {
                  return;
                }
                _bloc.add(event);
              },
              itemBuilder: (context) => [
                if (canPublish)
                  const PopupMenuItem(value: EditorPublished(), child: Text('Publicar el último borrador guardado')),
                if (canPublish && service.published != null)
                  const PopupMenuItem(value: EditorUnpublished(), child: Text('Quitar del catálogo')),
                if (canDelete) const PopupMenuItem(value: EditorDeleted(), child: Text('Eliminar')),
              ],
            ),
        ],
      ),
      body: Column(
        children: [
          if (state.busy) const LinearProgressIndicator(),
          Expanded(
            child: PageBody(
              children: [
                if (service != null)
                  Align(
                    alignment: Alignment.centerLeft,
                    child: Builder(
                      builder: (context) {
                        final (label, tone) = serviceStatus(service);
                        return StatusChip(label: label, tone: tone);
                      },
                    ),
                  ),
                _Panel(
                  title: 'Datos del servicio',
                  children: [
                    AppTextField(label: 'Nombre', controller: _name, maxLength: 60, error: fields['name']),
                    AppTextField(
                      label: 'Descripción corta',
                      controller: _short,
                      maxLength: 160,
                      helper: 'Se ve en la tarjeta del catálogo',
                      error: fields['short_description'],
                    ),
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      spacing: 12,
                      children: [
                        Expanded(
                          child: AppTextField(
                            label: 'Precio (pesos)',
                            controller: _price,
                            keyboardType: TextInputType.number,
                            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                            error: fields['price'],
                          ),
                        ),
                        Expanded(
                          child: AppTextField(
                            label: 'Duración (min)',
                            controller: _duration,
                            keyboardType: TextInputType.number,
                            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                            error: fields['duration_min'],
                          ),
                        ),
                      ],
                    ),
                    AppTextField(
                      label: 'Categoría',
                      controller: _category,
                      maxLength: 40,
                      helper: 'Ej. Manos, Pies, Acrílicas',
                      error: fields['category'],
                    ),
                    if (categories.isNotEmpty)
                      Wrap(
                        spacing: 8,
                        runSpacing: 4,
                        children: [
                          for (final category in categories)
                            ActionChip(
                              label: Text(category),
                              onPressed: () => setState(() => _category.text = category),
                            ),
                        ],
                      ),
                  ],
                ),
                _Panel(
                  title: 'Tarjeta del catálogo',
                  children: [
                    Text('Fondo', style: Theme.of(context).textTheme.labelLarge),
                    Wrap(
                      spacing: 8,
                      runSpacing: 4,
                      children: [
                        for (final background in CardBackground.values)
                          ChoiceChip(
                            avatar: CircleAvatar(backgroundColor: cardColors(background).$1),
                            label: Text(background.label),
                            selected: background == _background,
                            onSelected: (_) => setState(() => _background = background),
                          ),
                      ],
                    ),
                    Text('Insignia', style: Theme.of(context).textTheme.labelLarge),
                    SegmentedButton<CardBadge?>(
                      segments: [
                        const ButtonSegment(value: null, label: Text('Ninguna')),
                        for (final badge in CardBadge.values) ButtonSegment(value: badge, label: Text(badge.label)),
                      ],
                      selected: {_badge},
                      showSelectedIcon: false,
                      onSelectionChanged: (selected) => setState(() => _badge = selected.first),
                    ),
                    SwitchListTile(
                      contentPadding: EdgeInsets.zero,
                      title: const Text('Destacado'),
                      subtitle: const Text('Tarjeta más grande'),
                      value: _featured,
                      onChanged: (value) => setState(() => _featured = value),
                    ),
                    SwitchListTile(
                      contentPadding: EdgeInsets.zero,
                      title: const Text('Visible en el catálogo'),
                      subtitle: const Text('Apagado lo oculta aunque esté publicado'),
                      value: _active,
                      onChanged: (value) => setState(() => _active = value),
                    ),
                  ],
                ),
                _extrasPanel(context, fields),
                _sectionsPanel(context, state),
                if (state.error case final error?) MessageBanner(error),
                if (canSave)
                  AppButton(
                    label: 'Guardar borrador',
                    icon: Icons.check,
                    loading: state.action == EditorAction.saving,
                    onPressed: state.busy ? null : () => _bloc.add(EditorSaved(_content())),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _extrasPanel(BuildContext context, Map<String, String> fields) {
    final included = _included.toList();
    final scheme = Theme.of(context).colorScheme;

    return _Panel(
      title: 'Extras',
      description: _extras.isEmpty
          ? 'No hay extras en el catálogo para ofrecer.'
          : 'Marca los que ofrece este servicio. El precio y la duración son los de este servicio.',
      children: [
        for (final extra in _extras.values) ...[
          CheckboxListTile(
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            title: Text(extra.extra.name),
            subtitle: extra.extra.active ? null : const Text('Inactivo en el catálogo'),
            value: extra.included,
            onChanged: (value) => setState(() => extra.included = value ?? false),
          ),
          if (extra.included)
            Padding(
              padding: const EdgeInsets.only(left: 48),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 12,
                children: [
                  Expanded(
                    child: AppTextField(
                      label: 'Precio',
                      controller: extra.price,
                      keyboardType: TextInputType.number,
                      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                      error: fields['extras.${included.indexOf(extra)}.price'],
                    ),
                  ),
                  Expanded(
                    child: AppTextField(
                      label: 'Minutos',
                      controller: extra.duration,
                      keyboardType: TextInputType.number,
                      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                      error: fields['extras.${included.indexOf(extra)}.duration_min'],
                    ),
                  ),
                  Column(
                    children: [
                      Switch(value: extra.active, onChanged: (value) => setState(() => extra.active = value)),
                      Text('Activo', style: Theme.of(context).textTheme.labelSmall),
                    ],
                  ),
                ],
              ),
            ),
        ],
        if (fields['extras'] case final error?) Text(error, style: TextStyle(color: scheme.error)),
      ],
    );
  }

  Widget _sectionsPanel(BuildContext context, EditorReady state) {
    final scheme = Theme.of(context).colorScheme;

    void move(int from, int to) => setState(() => _sections.insert(to, _sections.removeAt(from)));

    return _Panel(
      title: 'Secciones del detalle',
      description: 'Se muestran en este orden en la página del servicio.',
      children: [
        for (final (i, section) in _sections.indexed)
          _SectionEditor(
            key: section.key,
            section: section,
            others: state.others,
            errors: {
              for (final MapEntry(:key, :value) in state.fields.entries)
                if (key.startsWith('sections.$i.')) key.substring('sections.$i.'.length): value,
            },
            onUp: i == 0 ? null : () => move(i, i - 1),
            onDown: i == _sections.length - 1 ? null : () => move(i, i + 1),
            onRemove: () => setState(() => _sections.removeAt(i).dispose()),
            onChanged: () => setState(() {}),
          ),
        if (state.fields['sections'] case final error?) Text(error, style: TextStyle(color: scheme.error)),
        Align(
          alignment: Alignment.centerLeft,
          child: PopupMenuButton<SectionType>(
            tooltip: 'Agregar sección',
            onSelected: (type) => setState(() => _sections.add(SectionDraft(Section(type: type)))),
            itemBuilder: (context) => [
              for (final type in SectionType.editable) PopupMenuItem(value: type, child: Text(type.label)),
            ],
            child: const IgnorePointer(
              child: AppButton.outlined(label: 'Agregar sección', icon: Icons.add, expand: false, onPressed: _noop),
            ),
          ),
        ),
      ],
    );
  }
}

void _noop() {}

extension<T> on T {
  T let(void Function(T) action) {
    action(this);
    return this;
  }
}

/// Un extra del catálogo en el editor: si el servicio lo ofrece y a qué
/// precio y duración. Si no lo ofrece trae los sugeridos.
class _ExtraDraft {
  _ExtraDraft(this.extra, ServiceExtra? offered)
    : included = offered != null,
      active = offered?.active ?? true,
      price = TextEditingController(text: '${offered?.price ?? extra.suggestedPrice}'),
      duration = TextEditingController(text: '${offered?.durationMin ?? extra.suggestedDurationMin}');

  final Extra extra;
  bool included;
  bool active;
  final TextEditingController price;
  final TextEditingController duration;

  ServiceExtra toServiceExtra() => ServiceExtra(
    extraId: extra.id,
    price: int.tryParse(price.text.trim()) ?? 0,
    durationMin: int.tryParse(duration.text.trim()) ?? 0,
    active: active,
  );

  void dispose() {
    price.dispose();
    duration.dispose();
  }
}

/// Los campos de una sección según su tipo. [errors] van sin el prefijo
/// `sections.N.`.
class _SectionEditor extends StatelessWidget {
  const _SectionEditor({
    super.key,
    required this.section,
    required this.others,
    required this.errors,
    required this.onUp,
    required this.onDown,
    required this.onRemove,
    required this.onChanged,
  });

  final SectionDraft section;
  final List<Service> others;
  final Map<String, String> errors;
  final VoidCallback? onUp;
  final VoidCallback? onDown;
  final VoidCallback onRemove;
  final VoidCallback onChanged;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;

    Widget field(String label, TextEditingController controller, String error, {int lines = 1, String? helper}) =>
        TextField(
          controller: controller,
          minLines: lines,
          maxLines: lines == 1 ? 1 : lines + 4,
          keyboardType: lines == 1 ? TextInputType.text : TextInputType.multiline,
          decoration: InputDecoration(
            labelText: label,
            helperText: helper,
            helperMaxLines: 2,
            errorText: errors[error],
          ),
        );

    Widget days(String label, TextEditingController controller, String error) => Expanded(
      child: TextField(
        controller: controller,
        keyboardType: TextInputType.number,
        inputFormatters: [FilteringTextInputFormatter.digitsOnly],
        decoration: InputDecoration(labelText: label, errorText: errors[error], errorMaxLines: 2),
      ),
    );

    return Card.outlined(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 8, 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 12,
          children: [
            Row(
              children: [
                Expanded(child: Text(section.type.label.toUpperCase(), style: text.labelMedium)),
                IconButton(tooltip: 'Subir sección', icon: const Icon(Icons.arrow_upward), onPressed: onUp),
                IconButton(tooltip: 'Bajar sección', icon: const Icon(Icons.arrow_downward), onPressed: onDown),
                IconButton(tooltip: 'Quitar sección', icon: const Icon(Icons.delete_outline), onPressed: onRemove),
              ],
            ),
            if (const [SectionType.process, SectionType.extras, SectionType.recommended].contains(section.type))
              field('Título', section.title, 'title'),
            if (section.type == SectionType.text) field('Título (opcional)', section.title, 'title'),
            ...switch (section.type) {
              SectionType.process => [field('Pasos, uno por línea', section.lines, 'steps', lines: 4)],
              SectionType.extras => [
                Text(
                  'Muestra los extras activos que marcaste arriba, con su precio y duración.',
                  style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                ),
              ],
              SectionType.recommended => [
                Text('Servicios (hasta 6)', style: text.labelLarge),
                Wrap(
                  spacing: 8,
                  runSpacing: 4,
                  children: [
                    for (final other in others)
                      FilterChip(
                        label: Text(other.draft.name),
                        selected: section.serviceIds.contains(other.id),
                        onSelected: (selected) {
                          selected ? section.serviceIds.add(other.id) : section.serviceIds.remove(other.id);
                          onChanged();
                        },
                      ),
                  ],
                ),
                if (errors['service_ids'] case final error?) Text(error, style: TextStyle(color: scheme.error)),
              ],
              SectionType.includes => [
                field('Incluye, uno por línea', section.lines, 'included', lines: 3),
                field('No incluye, uno por línea', section.otherLines, 'excluded', lines: 2),
              ],
              SectionType.aftercare => [
                field('Recomendaciones', section.text, 'text', lines: 3),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  spacing: 12,
                  children: [
                    days('Dura (días, opcional)', section.lastsDays, 'lasts_days'),
                    days('Retoque cada (días, opcional)', section.touchUpDays, 'touch_up_days'),
                  ],
                ),
              ],
              SectionType.warnings => [field('Advertencias, una por línea', section.lines, 'items', lines: 3)],
              SectionType.faq => [
                field(
                  'Preguntas frecuentes',
                  section.faq,
                  'items',
                  lines: 5,
                  helper: 'La pregunta en una línea y la respuesta debajo. Deja una línea en blanco entre preguntas.',
                ),
              ],
              SectionType.text => [
                field(
                  'Texto',
                  section.text,
                  'body',
                  lines: 5,
                  helper: 'Línea en blanco entre párrafos, "- " para listas, **negrita** y *cursiva*.',
                ),
              ],
              SectionType.gallery => const <Widget>[],
            },
          ],
        ),
      ),
    );
  }
}

/// Un grupo de campos con título.
class _Panel extends StatelessWidget {
  const _Panel({required this.title, this.description, required this.children});

  final String title;
  final String? description;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 12,
          children: [
            Text(title, style: text.titleMedium),
            if (description case final description?)
              Text(description, style: text.bodySmall?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant)),
            ...children,
          ],
        ),
      ),
    );
  }
}
