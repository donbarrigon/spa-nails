import 'package:flutter/material.dart';

import '../core/deps.dart';
import '../shell/app_shell.dart';

/// Barra superior de las pantallas. Colores y letra vienen de `appBarTheme`.
///
/// Con [showMenu] muestra la hamburguesa que abre el menú del shell, solo si
/// el shell lo tiene como menú desplegable (en escritorio está siempre visible).
/// Sin [showMenu] ni [leading], `AppBar` pone la flecha atrás si se puede volver.
class AppTopBar extends StatelessWidget implements PreferredSizeWidget {
  const AppTopBar({
    super.key,
    required this.title,
    this.actions = const [],
    this.leading,
    this.bottom,
    this.showMenu = false,
  });

  final String title;
  final List<Widget> actions;
  final Widget? leading;
  final PreferredSizeWidget? bottom;
  final bool showMenu;

  @override
  Size get preferredSize => Size.fromHeight(kToolbarHeight + (bottom?.preferredSize.height ?? 0));

  @override
  Widget build(BuildContext context) {
    // Cada página tiene su propio Scaffold: el menú está en el más externo (el del shell).
    final shell = context.findRootAncestorStateOfType<ScaffoldState>();
    final menu = showMenu && (shell?.hasDrawer ?? false)
        ? IconButton(tooltip: 'Menú', icon: const Icon(Icons.menu), onPressed: shell!.openDrawer)
        : null;

    return AppBar(
      title: Text(title),
      leading: leading ?? menu,
      actions: [...actions, if (showMenu) const _Bell(), const SizedBox(width: 8)],
      bottom: bottom,
    );
  }
}

/// La campana con los avisos sin leer; lleva a la sección de avisos.
class _Bell extends StatelessWidget {
  const _Bell();

  @override
  Widget build(BuildContext context) {
    final deps = AppDeps.of(context);
    if (deps.live.userId == null || deps.shell.value == AppSection.notifications) return const SizedBox.shrink();
    return ValueListenableBuilder(
      valueListenable: deps.live.inbox,
      builder: (context, inbox, _) => IconButton(
        tooltip: 'Avisos',
        onPressed: () => deps.shell.show(AppSection.notifications),
        icon: Badge(
          isLabelVisible: inbox.unread > 0,
          label: Text(inbox.unread > 99 ? '99+' : '${inbox.unread}'),
          child: const Icon(Icons.notifications_outlined),
        ),
      ),
    );
  }
}
