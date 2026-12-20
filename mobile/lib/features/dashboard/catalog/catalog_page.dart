import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/status_chip.dart';
import '../../../core/bloc/bloc_provider.dart';
import '../../../core/bloc/bloc_widgets.dart';
import '../../../core/deps.dart';
import '../../auth/session/session_bloc.dart';
import '../widgets/dashboard_views.dart';
import 'catalog_bloc.dart';
import 'service_editor_page.dart';

/// Servicios del catálogo en su orden. Se arrastran para cambiar el orden
/// (con `services.update`) y se tocan para editar el borrador.
class CatalogPage extends StatelessWidget {
  const CatalogPage({super.key});

  @override
  Widget build(BuildContext context) =>
      BlocProvider(create: () => CatalogBloc(AppDeps.of(context).catalogAdminApi), child: const _CatalogView());
}

class _CatalogView extends StatelessWidget {
  const _CatalogView();

  // Con cada cambio de la sesión: los permisos pueden cambiar al actualizarla.
  @override
  Widget build(BuildContext context) =>
      BlocBuilder<SessionState>(bloc: BlocProvider.of<SessionBloc>(context), builder: (context, _) => _build(context));

  Widget _build(BuildContext context) {
    final bloc = BlocProvider.of<CatalogBloc>(context);
    final canCreate = userCan(context, 'services.create');
    final canReorder = userCan(context, 'services.update');
    final canPublish = userCan(context, 'services.publish');

    Future<void> open({String? id, List<Section>? sections}) async {
      final changed = await Navigator.of(context).push<bool>(
        MaterialPageRoute(
          builder: (_) => ServiceEditorPage(serviceId: id, sections: sections),
        ),
      );
      if (changed ?? false) bloc.add(const CatalogRequested());
    }

    return Scaffold(
      appBar: AppTopBar(
        title: 'Servicios del spa',
        showMenu: true,
        actions: [
          IconButton(
            tooltip: 'Actualizar',
            icon: const Icon(Icons.refresh),
            onPressed: () => bloc.add(const CatalogRequested()),
          ),
        ],
      ),
      floatingActionButton: canCreate
          ? FloatingActionButton.extended(
              icon: const Icon(Icons.add),
              label: const Text('Nuevo servicio'),
              onPressed: () async {
                final template = await _chooseTemplate(context);
                if (template != null) await open(sections: template.sections);
              },
            )
          : null,
      body: BlocBuilder<CatalogState>(
        bloc: bloc,
        builder: (context, state) => switch (state) {
          CatalogLoading() => const Center(child: CircularProgressIndicator()),
          CatalogFailed(:final message) => FailureView(
            message: message,
            onRetry: () => bloc.add(const CatalogRequested()),
          ),
          CatalogLoaded(services: []) => const EmptyView(
            icon: Icons.design_services_outlined,
            message: 'Todavía no hay servicios. Crea el primero con una plantilla.',
          ),
          CatalogLoaded(:final services, :final saving, :final error) => Column(
            children: [
              if (saving) const LinearProgressIndicator(),
              if (error != null) Padding(padding: const EdgeInsets.all(16), child: MessageBanner(error)),
              Expanded(
                child: ReorderableListView.builder(
                  padding: const EdgeInsets.fromLTRB(16, 8, 16, 96),
                  buildDefaultDragHandles: false,
                  itemCount: services.length,
                  onReorderItem: (from, to) => bloc.add(CatalogReordered(from, to)),
                  itemBuilder: (context, i) => _ServiceTile(
                    key: ValueKey(services[i].id),
                    service: services[i],
                    index: i,
                    canReorder: canReorder && !saving,
                    onTap: () => open(id: services[i].id),
                    onPublish: canPublish && !saving && _needsPublishing(services[i])
                        ? () => bloc.add(CatalogPublished(services[i].id))
                        : null,
                  ),
                ),
              ),
            ],
          ),
        },
      ),
    );
  }

  /// Hoja con las plantillas de secciones; `null` si se cerró.
  Future<SectionTemplate?> _chooseTemplate(BuildContext context) => showModalBottomSheet<SectionTemplate>(
    context: context,
    showDragHandle: true,
    builder: (context) => FutureBuilder(
      future: AppDeps.of(context).catalogAdminApi.templates(),
      builder: (context, snapshot) => SafeArea(
        child: switch (snapshot) {
          AsyncSnapshot(hasError: true, :final error) => Padding(
            padding: const EdgeInsets.all(24),
            child: MessageBanner(errorMessage(error!)),
          ),
          AsyncSnapshot(:final data?) => ListView(
            shrinkWrap: true,
            children: [
              const ListTile(
                title: Text('Nuevo servicio'),
                subtitle: Text('Elige una plantilla. Después puedes agregar, quitar u ordenar las secciones.'),
              ),
              for (final template in data)
                ListTile(
                  leading: const Icon(Icons.article_outlined),
                  title: Text(template.name),
                  subtitle: Text(
                    template.sections.isEmpty
                        ? 'Sin secciones'
                        : template.sections.map((s) => s.type.label).join(' · '),
                  ),
                  onTap: () => Navigator.of(context).pop(template),
                ),
            ],
          ),
          _ => const Padding(
            padding: EdgeInsets.all(32),
            child: Center(child: CircularProgressIndicator()),
          ),
        },
      ),
    ),
  );
}

class _ServiceTile extends StatelessWidget {
  const _ServiceTile({
    super.key,
    required this.service,
    required this.index,
    required this.canReorder,
    required this.onTap,
    this.onPublish,
  });

  final Service service;
  final int index;
  final bool canReorder;
  final VoidCallback onTap;

  /// Publica el último borrador guardado; `null` = sin botón.
  final VoidCallback? onPublish;

  @override
  Widget build(BuildContext context) {
    final draft = service.draft;
    final (label, tone) = serviceStatus(service);

    return Card(
      margin: const EdgeInsets.symmetric(vertical: 4),
      child: ListTile(
        contentPadding: const EdgeInsets.fromLTRB(8, 4, 12, 4),
        leading: canReorder
            ? ReorderableDragStartListener(
                index: index,
                child: const Padding(padding: EdgeInsets.all(8), child: Icon(Icons.drag_indicator)),
              )
            : const SizedBox(width: 8),
        title: Text(draft.name),
        subtitle: Text('${draft.category} · ${formatMoney(draft.price)} · ${formatDuration(draft.durationMin)}'),
        trailing: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 150),
              child: StatusChip(label: label, tone: tone),
            ),
            if (onPublish != null)
              IconButton(tooltip: 'Publicar el borrador', icon: const Icon(Icons.publish), onPressed: onPublish),
          ],
        ),
        onTap: onTap,
      ),
    );
  }
}

/// Sin publicar, o con un borrador distinto de lo publicado.
bool _needsPublishing(Service service) => service.published == null || service.hasUnpublishedChanges;

/// Estado de publicación de un servicio y el tono de su chip.
(String, StatusTone) serviceStatus(Service service) => switch (service) {
  Service(published: null) => ('Sin publicar', StatusTone.neutral),
  Service(published: ServiceContent(active: false)) => ('Oculto', StatusTone.neutral),
  Service(hasUnpublishedChanges: true) => ('Cambios sin publicar', StatusTone.warning),
  _ => ('Publicado', StatusTone.success),
};
