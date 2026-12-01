import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/info_panel.dart';
import '../../../components/page_body.dart';
import '../../../core/format.dart';
import '../profile_page.dart';
import '../widgets/account_labels.dart';
import 'profile_header.dart';

/// Pantalla principal del perfil: los datos del usuario por grupos. "Editar"
/// lleva a la pantalla del grupo, igual que la barra inferior o el panel lateral.
class ProfileOverview extends StatelessWidget {
  const ProfileOverview({super.key, required this.user, required this.onEdit});

  final SessionUser user;
  final ValueChanged<ProfileTab> onEdit;

  static const _empty = '—';

  static String themeLabel(ThemePreference? theme) => switch (theme) {
        ThemePreference.light => 'Claro',
        ThemePreference.dark => 'Oscuro',
        null => 'Según el dispositivo',
      };

  Widget _edit(ProfileTab tab) =>
      AppButton.text(label: 'Editar', icon: Icons.edit_outlined, onPressed: () => onEdit(tab));

  @override
  Widget build(BuildContext context) => PageBody(
        children: [
          ProfileHeader(user: user),
          InfoPanel(
            title: ProfileTab.account.title,
            icon: ProfileTab.account.icon,
            action: _edit(ProfileTab.account),
            rows: [
              ('Correo', Text(user.email)),
              ('Estado del correo', AccountLabels.verified(user.emailVerified)),
              ('Teléfono', Text(user.phone)),
              ('Estado del teléfono', AccountLabels.verified(user.phoneVerified)),
              ('Verificación en dos pasos', AccountLabels.twoFactor(user.twoFactor)),
              ('Google', AccountLabels.google(user.googleLinked)),
            ],
          ),
          InfoPanel(
            title: ProfileTab.personal.title,
            icon: ProfileTab.personal.icon,
            action: _edit(ProfileTab.personal),
            rows: [
              ('Nombre', Text(user.name)),
              ('Usuario', Text('@${user.nickname}')),
              ('Fecha de nacimiento', Text(switch (user.birthdate) {
                final date? => formatDate(date, utc: true),
                null => _empty,
              })),
              ('Documento', Text(switch ((user.documentType, user.document)) {
                (final type?, final number?) => '${type.code} $number',
                _ => _empty,
              })),
              ('Dirección', Text(user.address ?? _empty)),
              ('Ciudad', Text(user.city ?? _empty)),
            ],
          ),
          InfoPanel(
            title: ProfileTab.preferences.title,
            icon: ProfileTab.preferences.icon,
            action: _edit(ProfileTab.preferences),
            rows: [('Tema', Text(themeLabel(user.theme)))],
          ),
        ],
      );
}
