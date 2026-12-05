import 'package:client/client.dart';
import 'package:web/web.dart' as web;

import '../components/app_button.dart';
import '../components/message_banner.dart';
import '../core/page.dart';

/// Enlaces de la cuenta con un botón: confirmar el correo nuevo y deshacer un
/// cambio de correo o teléfono. Al pulsar, envía el token de la URL
/// (`?token=...`) a `data-endpoint` con `data-method`.
void initTokenLinkPage() {
  final root = query('#token-link');
  if (root == null) return;
  final endpoint = root.getAttribute('data-endpoint')!;
  final method = root.getAttribute('data-method') ?? 'POST';
  final token = Uri.parse(web.window.location.href).queryParameters['token']?.trim() ?? '';
  final reason = query('#token-link-reason', root)!;
  final error = MessageBanner.byId('token-link-error');

  void invalid(String message) {
    reason.textContent = message;
    showState(root, 'invalid');
  }

  if (token.isEmpty) {
    invalid('El enlace está incompleto. Ábrelo nuevamente desde el mensaje que recibiste.');
  }

  final submitElement = query('#token-link-submit', root)!;
  final submit = AppButton(submitElement);
  submitElement.onClick.listen((_) async {
    error.message = null;
    submit.loading = true;
    try {
      await api(endpoint, method: method, body: {'token': token});
      showState(root, 'done');
    } on ApiException catch (e) {
      submit.loading = false;
      switch (e.status) {
        // 404: no existe, ya se usó o venció. 422: el token no tiene el formato.
        case 404 || 422:
          invalid('Este enlace venció o ya fue utilizado.');
        // 409: el correo o teléfono ya es de otra cuenta. 410: la cuenta se
        // borró o el cambio se canceló.
        case 409 || 410:
          invalid(e.message);
        default:
          error.message = ApiErrors.of(e);
      }
    }
  });
}
