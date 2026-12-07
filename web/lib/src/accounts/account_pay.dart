import 'dart:async';

import 'package:client/client.dart';
import 'package:web/web.dart' as web;

import '../components/app_button.dart';
import '../components/app_text_field.dart';
import '../components/message_banner.dart';
import '../core/page.dart';
import '../inbox/inbox.dart';

/// Pagar una cuenta desde su detalle (`accounts/show.html`): en línea con
/// Wompi, con el saldo a favor, y poner o quitar un código de descuento.
void initAccountPay() {
  final root = query('#account-pay');
  if (root == null) return;
  _AccountPay(root).start();
}

final class _AccountPay {
  _AccountPay(this.root) : _error = MessageBanner.byId('pay-error');

  final web.Element root;
  final MessageBanner _error;
  final _api = BillingApi(browserApi);

  late final _id = root.getAttribute('data-account')!;

  void start() {
    _onClick('#pay-online', (button) async {
      final url = await _api.checkoutUrl(_id);
      web.window.location.href = url;
    });
    _onClick('#pay-balance', (_) async {
      await _api.payWithBalance(_id);
      _reload();
    });
    _onClick('#code-remove', (_) async {
      await _api.removeCode(_id);
      _reload();
    });
    final form = query('#code-form', root);
    if (form == null) return;
    final code = AppTextField.of(form, 'code');
    final submit = AppButton(query('#code-submit', form)!);
    form.onSubmit.listen((e) {
      e.preventDefault();
      unawaited(() async {
        code.error = null;
        if (code.value.trim().isEmpty) {
          code.error = 'Escribe el código.';
          return;
        }
        submit.loading = true;
        try {
          await _api.applyCode(_id, code.value);
          _reload();
        } on ApiException catch (e) {
          submit.loading = false;
          code.error = e.fields['code'] ?? ApiErrors.of(e);
        }
      }());
    });
  }

  void _onClick(String selector, Future<void> Function(web.Element) action) {
    final element = query(selector, root);
    if (element == null) return;
    final button = AppButton(element);
    element.onClick.listen((_) {
      unawaited(() async {
        _error.message = null;
        button.loading = true;
        try {
          await action(element);
        } on ApiException catch (e) {
          button.loading = false;
          _error.message = e.fields.isEmpty ? ApiErrors.of(e) : e.fields.values.first;
        }
      }());
    });
  }

  void _reload() => go(web.window.location.pathname);
}
