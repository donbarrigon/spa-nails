import 'package:client/client.dart';
import 'package:shared/shared.dart';
import 'package:web/web.dart' as web;

import '../components/message_banner.dart';
import '../components/snack_bar.dart';
import '../core/page.dart';

/// Preferencias: el tema claro u oscuro, que se aplica al instante, y por
/// dónde llegan los avisos, que se guardan al marcar cada casilla.
void initPreferencesPage() {
  _initNotices();
  final options = queryAll('[data-theme-option]');
  if (options.isEmpty) return;
  final error = MessageBanner.byId('preferences-error');

  void select(ThemePreference theme) {
    for (final option in options) {
      option.setAttribute('aria-pressed', '${option.getAttribute('data-theme-option') == theme.name}');
    }
    web.document.documentElement!.setAttribute('data-theme', theme.name);
    query('#theme-help')!.textContent = 'Se aplica en todos tus dispositivos al iniciar sesión.';
  }

  for (final option in options) {
    final theme = ThemePreference.tryParse(option.getAttribute('data-theme-option'))!;
    option.onClick.listen((_) async {
      if (option.getAttribute('aria-pressed') == 'true') return;
      for (final o in options) {
        o.toggleAttribute('disabled', true);
      }
      error.message = null;
      try {
        await api(
          '/api/users/profile/preferences',
          method: 'PUT',
          body: PreferencesValidator(theme: theme).toJson(),
        );
        select(theme);
        showSnackBar(theme == ThemePreference.dark ? 'Tema oscuro activado' : 'Tema claro activado');
      } on ApiException catch (e) {
        error.message = ProfileErrors.of(e).$1 ?? ApiErrors.of(e);
      } finally {
        for (final o in options) {
          o.toggleAttribute('disabled', false);
        }
      }
    });
  }
}

void _initNotices() {
  final form = query('#notice-settings');
  if (form == null) return;
  final boxes = [for (final e in queryAll('input[type=checkbox]', form)) e as web.HTMLInputElement];
  final error = MessageBanner.byId('notice-settings-error');

  Set<NoticeChannel> checked(String group) => {
    for (final box in boxes)
      if (box.name == group && box.checked) ?NoticeChannel.tryParse(box.value),
  };

  for (final box in boxes) {
    // Cada cambio manda todas las casillas: el último en llegar gana.
    box.onChange.listen((_) async {
      error.message = null;
      final settings = NoticeSettings(appointments: checked('appointments'), promotions: checked('promotions'));
      try {
        await api('/api/users/profile/notifications', method: 'PUT', body: settings.toJson());
        showSnackBar('Guardamos tus avisos.');
      } on ApiException catch (e) {
        box.checked = !box.checked;
        error.message = e.fields.values.firstOrNull ?? ProfileErrors.of(e).$1 ?? ApiErrors.of(e);
      }
    });
  }
}
