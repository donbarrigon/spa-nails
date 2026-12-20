import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/info_panel.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../core/deps.dart';
import '../profile_form.dart';

/// Preferencias de la app: el tema y por dónde llegan los avisos.
class PreferencesPage extends StatelessWidget {
  const PreferencesPage({super.key, required this.user});

  final SessionUser user;

  @override
  Widget build(BuildContext context) => ProfileForm(
    builder: (context, state, submit) {
      final text = Theme.of(context).textTheme;
      final scheme = Theme.of(context).colorScheme;

      void choose(ThemePreference theme) {
        final form = PreferencesValidator(theme: theme);
        final api = AppDeps.of(context).profileApi;
        submit(() => api.updatePreferences(form), form: form);
      }

      return PageBody(
        children: [
          InfoPanel(
            title: 'Tema',
            icon: Icons.palette_outlined,
            footer: [
              Text(
                user.theme == null
                    ? 'Ahora la app usa el tema de tu dispositivo. Elige uno para usarlo siempre.'
                    : 'Se aplica en todos tus dispositivos al iniciar sesión.',
                style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
              ),
              Padding(
                padding: const EdgeInsets.only(bottom: 4),
                child: SegmentedButton<ThemePreference>(
                  segments: const [
                    ButtonSegment(
                      value: ThemePreference.light,
                      icon: Icon(Icons.light_mode_outlined),
                      label: Text('Claro'),
                    ),
                    ButtonSegment(
                      value: ThemePreference.dark,
                      icon: Icon(Icons.dark_mode_outlined),
                      label: Text('Oscuro'),
                    ),
                  ],
                  selected: {?user.theme},
                  emptySelectionAllowed: true,
                  showSelectedIcon: false,
                  onSelectionChanged: state.submitting
                      ? null
                      : (selected) {
                          if (selected.singleOrNull case final theme?) choose(theme);
                        },
                ),
              ),
              if (state.error case final error?) MessageBanner(error),
            ],
          ),
          _NoticesPanel(user: user),
        ],
      );
    },
  );
}

/// Por dónde llegan los avisos de sus citas y las promociones. Cada cambio
/// se guarda al tocarlo.
class _NoticesPanel extends StatelessWidget {
  const _NoticesPanel({required this.user});

  final SessionUser user;

  @override
  Widget build(BuildContext context) => ValueListenableBuilder(
    valueListenable: AppDeps.of(context).live.config,
    builder: (context, config, _) => ProfileForm(
      successMessage: (_) => 'Guardamos tus avisos.',
      builder: (context, state, submit) {
        final text = Theme.of(context).textTheme;
        final scheme = Theme.of(context).colorScheme;
        final notices = user.notices;

        void save(NoticeSettings settings) {
          final api = AppDeps.of(context).profileApi;
          submit(() => api.updateNotices(settings));
        }

        /// null = no se puede elegir, con el motivo.
        String? blocked(NoticeChannel channel) => switch (channel) {
          NoticeChannel.email when !user.emailVerified => 'Verifica tu correo en Cuenta para elegirlo.',
          NoticeChannel.whatsapp when !user.phoneVerified => 'Verifica tu teléfono en Cuenta para elegirlo.',
          _ => null,
        };

        Widget option(NoticeChannel channel, Set<NoticeChannel> selected, void Function(Set<NoticeChannel>) onChanged) {
          final reason = blocked(channel);
          final on = selected.contains(channel);
          return SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(channel.label),
            subtitle: reason == null ? null : Text(reason),
            value: on,
            onChanged: state.submitting || (reason != null && !on)
                ? null
                : (value) => onChanged(value ? {...selected, channel} : ({...selected}..remove(channel))),
          );
        }

        final hint = text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant);
        return InfoPanel(
          title: 'Avisos',
          icon: Icons.notifications_outlined,
          footer: [
            Text('Tus citas', style: text.titleSmall),
            Text(
              'Los avisos de tus citas (confirmación, recordatorio, cambios y cuentas) siempre llegan a la app. '
              'También puedes recibirlos por:',
              style: hint,
            ),
            for (final channel in [NoticeChannel.email, if (config.whatsAppAppointments) NoticeChannel.whatsapp])
              option(channel, notices.appointments, (set) => save(notices.copyWith(appointments: set))),
            const Divider(),
            Text('Promociones', style: text.titleSmall),
            Text('Solo te las enviamos por los medios que aceptes. Puedes quitarlos cuando quieras.', style: hint),
            for (final channel in [
              NoticeChannel.push,
              NoticeChannel.email,
              if (config.whatsAppPromotions) NoticeChannel.whatsapp,
            ])
              option(channel, notices.promotions, (set) => save(notices.copyWith(promotions: set))),
            if (state.error case final error?) MessageBanner(error),
          ],
        );
      },
    ),
  );
}
