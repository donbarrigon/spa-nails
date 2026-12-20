import 'package:flutter/material.dart';

import '../components/app_button.dart';
import '../components/brand_mark.dart';
import '../core/bloc/bloc_provider.dart';
import '../core/bloc/bloc_widgets.dart';
import '../core/router.dart';
import '../features/auth/session/session_bloc.dart';
import '../core/deps.dart';
import '../features/messages/chat_widgets.dart';
import 'app_shell.dart';

/// Menú lateral: secciones arriba y la cuenta abajo.
/// [permanent]: fijo en la pantalla (escritorio) en vez de desplegable.
class AppDrawer extends StatelessWidget {
  const AppDrawer({super.key, required this.selected, required this.onSelected, this.permanent = false});

  final AppSection selected;
  final ValueChanged<AppSection> onSelected;
  final bool permanent;

  @override
  Widget build(BuildContext context) {
    final session = BlocProvider.of<SessionBloc>(context);
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;

    /// Cierra el menú desplegable antes de navegar.
    void go(void Function() navigate) {
      if (!permanent) Scaffold.maybeOf(context)?.closeDrawer();
      navigate();
    }

    final content = SafeArea(
      child: BlocBuilder<SessionState>(
        bloc: session,
        builder: (context, state) {
          final user = state is SessionActive ? state.user : null;
          final dashboard = [
            for (final section in AppSection.values)
              if (section.inDashboard && section.visibleTo(user)) section,
          ];

          Widget tile(AppSection section, {bool inset = true}) => Padding(
            padding: EdgeInsets.symmetric(horizontal: inset ? 12 : 0, vertical: 2),
            child: ListTile(
              selected: section == selected,
              leading: Icon(section.icon),
              title: Text(section.label),
              trailing: switch (section) {
                AppSection.messages || AppSection.notifications => ValueListenableBuilder(
                  valueListenable: AppDeps.of(context).live.inbox,
                  builder: (context, inbox, _) =>
                      UnreadBadge(section == AppSection.messages ? inbox.unreadMessages : inbox.unread),
                ),
                _ => null,
              },
              onTap: () => go(() => onSelected(section)),
            ),
          );

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Padding(
                padding: EdgeInsets.fromLTRB(20, 20, 20, 16),
                child: Align(alignment: Alignment.centerLeft, child: BrandMark(size: 40)),
              ),
              if (state case SessionActive(:final user))
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(user.name, style: text.titleMedium),
                      Text(
                        user.email,
                        style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                        overflow: TextOverflow.ellipsis,
                      ),
                    ],
                  ),
                ),
              Expanded(
                child: ListView(
                  padding: EdgeInsets.zero,
                  children: [
                    for (final section in AppSection.values)
                      if (!section.inDashboard && section.visibleTo(user)) tile(section),
                    if (dashboard.isNotEmpty) ...[
                      Padding(
                        padding: const EdgeInsets.fromLTRB(28, 16, 28, 4),
                        child: Text('Dashboard', style: text.labelLarge?.copyWith(color: scheme.onSurfaceVariant)),
                      ),
                      for (final group in DashboardGroup.values)
                        if (dashboard.any((section) => section.group == group))
                          Padding(
                            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 2),
                            child: ExpansionTile(
                              key: PageStorageKey(group),
                              leading: Icon(group.icon),
                              title: Text(group.label),
                              initiallyExpanded: selected.group == group,
                              shape: const Border(),
                              collapsedShape: const Border(),
                              childrenPadding: const EdgeInsets.only(left: 12),
                              children: [
                                for (final section in dashboard)
                                  if (section.group == group) tile(section, inset: false),
                              ],
                            ),
                          ),
                    ],
                  ],
                ),
              ),
              Padding(
                padding: const EdgeInsets.all(16),
                child: switch (state) {
                  SessionActive() => AppButton.outlined(
                    label: 'Cerrar sesión',
                    icon: Icons.logout,
                    onPressed: () => go(() => session.add(const SessionLogoutRequested())),
                  ),
                  // Botones secundarios: el principal ya está en el contenido.
                  SessionGuest() => Column(
                    spacing: 4,
                    children: [
                      AppButton.outlined(label: 'Iniciar sesión', onPressed: () => go(() => Routes.toLogin(context))),
                      AppButton.text(
                        label: 'Crear cuenta',
                        expand: true,
                        onPressed: () => go(() => Routes.toRegister(context)),
                      ),
                    ],
                  ),
                  SessionChecking() => const SizedBox.shrink(),
                },
              ),
            ],
          );
        },
      ),
    );

    return permanent ? Material(color: scheme.surfaceContainerLow, child: content) : Drawer(child: content);
  }
}
