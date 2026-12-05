import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../core/bloc/bloc_provider.dart';
import '../../auth/session/session_bloc.dart';

/// El mensaje para el usuario de un error al hablar con la API.
String errorMessage(Object error) => error is ApiException ? ApiErrors.of(error) : ApiErrors.generic;

/// El usuario de la sesión. Las pantallas del dashboard solo se muestran con
/// sesión (ver `AppSection.visibleTo`).
SessionUser? currentUser(BuildContext context) => switch (BlocProvider.of<SessionBloc>(context).state) {
  SessionActive(:final user) => user,
  _ => null,
};

/// Si el usuario puede la acción de una policy, ej. `services.publish`. Solo
/// decide qué mostrar: el backend la revisa de nuevo.
bool userCan(BuildContext context, String permission) => currentUser(context)?.can(permission) ?? false;

/// Error al cargar, con "Reintentar".
class FailureView extends StatelessWidget {
  const FailureView({super.key, required this.message, required this.onRetry});

  final String message;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) => Center(
    child: Padding(
      padding: const EdgeInsets.all(24),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 16,
        children: [
          Icon(Icons.cloud_off_outlined, size: 40, color: Theme.of(context).colorScheme.onSurfaceVariant),
          Text(message, textAlign: TextAlign.center),
          AppButton.outlined(label: 'Reintentar', expand: false, onPressed: onRetry),
        ],
      ),
    ),
  );
}

/// Lista vacía.
class EmptyView extends StatelessWidget {
  const EmptyView({super.key, required this.icon, required this.message});

  final IconData icon;
  final String message;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          spacing: 12,
          children: [
            Icon(icon, size: 40, color: scheme.onSurfaceVariant),
            Text(
              message,
              textAlign: TextAlign.center,
              style: Theme.of(context).textTheme.bodyLarge?.copyWith(color: scheme.onSurfaceVariant),
            ),
          ],
        ),
      ),
    );
  }
}

/// Pide confirmar una acción que no se deshace fácil. `true` si confirmó.
Future<bool> confirm(
  BuildContext context, {
  required String title,
  required String message,
  required String action,
}) async =>
    await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(title),
        content: Text(message),
        actions: [
          AppButton.text(label: 'Cancelar', onPressed: () => Navigator.of(context).pop(false)),
          AppButton(label: action, expand: false, onPressed: () => Navigator.of(context).pop(true)),
        ],
      ),
    ) ??
    false;

/// Aviso pasajero abajo de la pantalla.
void showMessage(BuildContext context, String message) =>
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(message)));
