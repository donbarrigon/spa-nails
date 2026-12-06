import 'package:flutter/material.dart';

import '../../../components/app_button.dart';

/// Una acción del editor de servicios. Como la navegación del perfil, va en
/// la barra inferior en celular y tablet ([EditorCommandBar]) y en el panel de
/// la derecha en escritorio ([EditorCommandPanel]).
class EditorCommand {
  const EditorCommand({
    required this.label,
    required this.shortLabel,
    required this.icon,
    required this.onPressed,
    this.loading = false,
    this.primary = false,
    this.destructive = false,
    this.inBar = true,
  });

  /// En el panel y en el menú "Más".
  final String label;

  /// En la barra inferior, donde no cabe [label].
  final String shortLabel;
  final IconData icon;

  /// `null` = desactivada (mientras se hace otra).
  final VoidCallback? onPressed;
  final bool loading;

  /// La acción principal: resaltada, y un solo botón primario por pantalla.
  final bool primary;
  final bool destructive;

  /// En la barra inferior; si no, va al menú "Más".
  final bool inBar;
}

/// Acciones abajo, como la barra de navegación del perfil. Las que no van en
/// la barra quedan en "Más".
class EditorCommandBar extends StatelessWidget {
  const EditorCommandBar({super.key, required this.commands});

  final List<EditorCommand> commands;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final more = [...commands.where((c) => !c.inBar)];

    Widget item({
      required IconData icon,
      required String label,
      required String tooltip,
      required bool primary,
      required bool loading,
      Color? color,
      VoidCallback? onPressed,
    }) {
      final enabled = onPressed != null && !loading;
      final ink = !enabled ? scheme.onSurface.withValues(alpha: 0.38) : (color ?? scheme.onSurfaceVariant);
      return Expanded(
        child: Tooltip(
          message: tooltip,
          child: InkWell(
            borderRadius: BorderRadius.circular(16),
            onTap: enabled ? onPressed : null,
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                spacing: 4,
                children: [
                  Container(
                    width: 56,
                    height: 32,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      color: primary && enabled ? scheme.primary : null,
                      borderRadius: BorderRadius.circular(16),
                    ),
                    child: loading
                        ? const SizedBox.square(dimension: 18, child: CircularProgressIndicator(strokeWidth: 2))
                        : Icon(icon, color: primary && enabled ? scheme.onPrimary : ink),
                  ),
                  Text(
                    label,
                    style: text.labelMedium?.copyWith(color: ink),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ],
              ),
            ),
          ),
        ),
      );
    }

    return Material(
      color: scheme.surfaceContainer,
      child: SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
          child: Row(
            children: [
              for (final command in commands.where((c) => c.inBar))
                item(
                  icon: command.icon,
                  label: command.shortLabel,
                  tooltip: command.label,
                  primary: command.primary,
                  loading: command.loading,
                  color: command.destructive ? scheme.error : null,
                  onPressed: command.onPressed,
                ),
              if (more.isNotEmpty)
                Expanded(
                  child: PopupMenuButton<EditorCommand>(
                    tooltip: 'Más acciones',
                    enabled: more.any((c) => c.onPressed != null),
                    onSelected: (command) => command.onPressed?.call(),
                    itemBuilder: (context) => [
                      for (final command in more)
                        PopupMenuItem(
                          value: command,
                          enabled: command.onPressed != null,
                          child: ListTile(
                            contentPadding: EdgeInsets.zero,
                            leading: Icon(command.icon, color: command.destructive ? scheme.error : null),
                            title: Text(
                              command.label,
                              style: command.destructive ? TextStyle(color: scheme.error) : null,
                            ),
                          ),
                        ),
                    ],
                    child: Padding(
                      padding: const EdgeInsets.symmetric(vertical: 8),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        spacing: 4,
                        children: [
                          SizedBox(height: 32, child: Icon(Icons.more_horiz, color: scheme.onSurfaceVariant)),
                          Text('Más', style: text.labelMedium?.copyWith(color: scheme.onSurfaceVariant)),
                        ],
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Acciones a la derecha del formulario en escritorio, como el panel del
/// perfil: la principal arriba como botón, las demás en lista.
class EditorCommandPanel extends StatelessWidget {
  const EditorCommandPanel({super.key, required this.commands, this.header, this.footer});

  final List<EditorCommand> commands;

  /// Debajo del título, antes de las acciones (el estado del servicio).
  final Widget? header;

  /// Al final (una nota sobre guardar y publicar).
  final Widget? footer;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;

    return Material(
      color: scheme.surfaceContainerLow,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(12, 20, 12, 20),
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 0, 12, 12),
            child: Text('ACCIONES', style: text.labelSmall?.copyWith(color: scheme.onSurfaceVariant, letterSpacing: 1)),
          ),
          if (header case final header?) Padding(padding: const EdgeInsets.fromLTRB(12, 0, 12, 12), child: header),
          for (final command in commands.where((c) => c.primary))
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 0, 12, 8),
              child: AppButton(
                label: command.label,
                icon: command.icon,
                loading: command.loading,
                onPressed: command.onPressed,
              ),
            ),
          for (final command in commands.where((c) => !c.primary))
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 2),
              child: ListTile(
                enabled: command.onPressed != null && !command.loading,
                leading: command.loading
                    ? const SizedBox.square(dimension: 20, child: CircularProgressIndicator(strokeWidth: 2))
                    : Icon(command.icon, color: command.destructive ? scheme.error : null),
                title: Text(command.label, style: command.destructive ? TextStyle(color: scheme.error) : null),
                onTap: command.onPressed,
              ),
            ),
          if (footer case final footer?) Padding(padding: const EdgeInsets.fromLTRB(12, 12, 12, 0), child: footer),
        ],
      ),
    );
  }
}
