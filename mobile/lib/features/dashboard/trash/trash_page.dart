import 'package:flutter/material.dart';

import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../core/bloc/bloc_provider.dart';
import '../../../core/bloc/bloc_widgets.dart';
import '../../../core/deps.dart';
import '../../../core/format.dart';
import '../widgets/dashboard_views.dart';
import 'trash_bloc.dart';

/// La papelera: lo que se eliminó (servicios, extras, cuentas cerradas). Se
/// recupera con sus datos de antes; borrar del todo solo lo puede el admin.
class TrashPage extends StatelessWidget {
  const TrashPage({super.key});

  @override
  Widget build(BuildContext context) =>
      BlocProvider(create: () => TrashBloc(AppDeps.of(context).trashApi), child: const _TrashView());
}

class _TrashView extends StatelessWidget {
  const _TrashView();

  @override
  Widget build(BuildContext context) {
    final bloc = BlocProvider.of<TrashBloc>(context);

    return Scaffold(
      appBar: AppTopBar(
        title: 'Papelera',
        showMenu: true,
        actions: [
          IconButton(
            tooltip: 'Actualizar',
            icon: const Icon(Icons.refresh),
            onPressed: () => bloc.add(const TrashRequested()),
          ),
        ],
      ),
      body: BlocListener<TrashState>(
        bloc: bloc,
        listener: (context, state) {
          if (state case TrashLoaded(:final notice?)) showMessage(context, notice);
        },
        child: BlocBuilder<TrashState>(
          bloc: bloc,
          builder: (context, state) => switch (state) {
            TrashLoading() => const Center(child: CircularProgressIndicator()),
            TrashFailed(:final message) => FailureView(
              message: message,
              onRetry: () => bloc.add(const TrashRequested()),
            ),
            TrashLoaded(items: []) => const EmptyView(icon: Icons.delete_outline, message: 'La papelera está vacía.'),
            TrashLoaded(:final items, :final busy, :final error) => ListView(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 32),
              children: [
                if (error != null) Padding(padding: const EdgeInsets.only(bottom: 8), child: MessageBanner(error)),
                for (final item in items)
                  Card(
                    margin: const EdgeInsets.symmetric(vertical: 4),
                    child: ListTile(
                      title: Text(item.name.isEmpty ? 'Sin nombre' : item.name),
                      subtitle: Text('${item.entityLabel} · eliminado el ${formatDate(item.deletedAt)}'),
                      trailing: busy == item.id
                          ? const SizedBox.square(dimension: 24, child: CircularProgressIndicator(strokeWidth: 2))
                          : Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                IconButton(
                                  tooltip: 'Recuperar ${item.name}',
                                  icon: const Icon(Icons.restore),
                                  onPressed: busy == null ? () => bloc.add(TrashRestored(item)) : null,
                                ),
                                if (item.canForceDelete)
                                  IconButton(
                                    tooltip: 'Borrar del todo ${item.name}',
                                    icon: const Icon(Icons.delete_forever_outlined),
                                    onPressed: busy != null
                                        ? null
                                        : () async {
                                            if (await confirm(
                                              context,
                                              title: 'Borrar del todo',
                                              message: '${item.name} se borra para siempre y no se puede recuperar.',
                                              action: 'Borrar',
                                            )) {
                                              bloc.add(TrashForceDeleted(item));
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
