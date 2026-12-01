import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';
import 'package:shared/shared.dart';

import '../../../components/message_banner.dart';
import '../../../components/user_avatar.dart';
import '../../../core/api.dart';
import '../../../core/deps.dart';
import '../../../core/format.dart';
import '../profile_form.dart';

/// Cabecera del perfil: imagen de fondo, foto, nombre y usuario. La foto y el
/// fondo se cambian o se quitan desde sus botones de cámara.
class ProfileHeader extends StatefulWidget {
  const ProfileHeader({super.key, required this.user});

  final SessionUser user;

  static const _avatarSize = 88.0;

  /// Lo que la foto (con su anillo de 4 px) baja por debajo del fondo: la mitad.
  static const _overhang = (_avatarSize + 8) / 2;

  @override
  State<ProfileHeader> createState() => _ProfileHeaderState();
}

class _ProfileHeaderState extends State<ProfileHeader> {
  /// Mensaje del SnackBar de la acción en curso.
  String? _success;

  /// Lado mayor con el que se piden las imágenes a la galería (Android e iOS
  /// las reducen y recomprimen; en escritorio llegan tal cual).
  static const _maxSide = {ProfileImage.avatar: 1024.0, ProfileImage.banner: 2048.0};

  Future<void> _openMenu(ProfileImage image, ProfileSubmit submit) async {
    final hasImage = switch (image) {
      ProfileImage.avatar => widget.user.avatar.isNotEmpty,
      ProfileImage.banner => widget.user.banner.isNotEmpty,
    };
    final noun = image == ProfileImage.avatar ? 'foto' : 'imagen de fondo';

    final action = await showModalBottomSheet<_Action>(
      context: context,
      showDragHandle: true,
      builder: (context) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.photo_library_outlined),
              title: Text(hasImage ? 'Cambiar $noun' : 'Elegir $noun'),
              subtitle: Text('JPG, PNG o WebP de hasta ${image.maxMb} MB'),
              onTap: () => Navigator.pop(context, _Action.pick),
            ),
            if (hasImage)
              ListTile(
                leading: const Icon(Icons.delete_outline),
                title: Text('Quitar $noun'),
                onTap: () => Navigator.pop(context, _Action.remove),
              ),
          ],
        ),
      ),
    );
    if (!mounted || action == null) return;

    final api = AppDeps.of(context).profileApi;
    switch (action) {
      case _Action.pick:
        final file = await ImagePicker().pickImage(
          source: ImageSource.gallery,
          maxWidth: _maxSide[image],
          maxHeight: _maxSide[image],
          imageQuality: 85,
        );
        if (file == null) return;
        final bytes = await file.readAsBytes();
        _success = image == ProfileImage.avatar ? 'Foto actualizada' : 'Imagen de fondo actualizada';
        submit(() => switch (image) {
              ProfileImage.avatar => api.updateAvatar(bytes, file.name),
              ProfileImage.banner => api.updateBanner(bytes, file.name),
            });
      case _Action.remove:
        _success = image == ProfileImage.avatar ? 'Foto eliminada' : 'Imagen de fondo eliminada';
        submit(() => switch (image) {
              ProfileImage.avatar => api.deleteAvatar(),
              ProfileImage.banner => api.deleteBanner(),
            });
    }
  }

  @override
  Widget build(BuildContext context) => ProfileForm(
        successMessage: (_) => _success,
        builder: (context, state, submit) {
          final user = widget.user;
          final text = Theme.of(context).textTheme;
          final scheme = Theme.of(context).colorScheme;
          final busy = state.submitting;

          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 12,
            children: [
              // Flutter solo entrega toques dentro de los límites del Stack: el
              // espacio de la foto que cuelga bajo el fondo va dentro, como padding.
              Stack(
                children: [
                  Padding(
                    padding: const EdgeInsets.only(bottom: ProfileHeader._overhang),
                    child: _Banner(url: backendUrl(user.banner)),
                  ),
                  Positioned(
                    top: 8,
                    right: 8,
                    child: _EditButton(
                      tooltip: 'Imagen de fondo',
                      onPressed: busy ? null : () => _openMenu(ProfileImage.banner, submit),
                    ),
                  ),
                  Positioned(
                    left: 16,
                    bottom: 0,
                    child: Stack(
                      children: [
                        // Anillo del color del fondo para separar la foto del banner.
                        DecoratedBox(
                          decoration: BoxDecoration(shape: BoxShape.circle, color: scheme.surface),
                          child: Padding(
                            padding: const EdgeInsets.all(4),
                            child: UserAvatar(
                              name: user.name,
                              imageUrl: backendUrl(user.avatar),
                              size: ProfileHeader._avatarSize,
                            ),
                          ),
                        ),
                        Positioned(
                          right: 0,
                          bottom: 0,
                          child: _EditButton(
                            tooltip: 'Foto de perfil',
                            onPressed: busy ? null : () => _openMenu(ProfileImage.avatar, submit),
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 2,
                children: [
                  Text(user.name, style: text.headlineSmall),
                  Text('@${user.nickname}', style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant)),
                  Text(
                    'Cuenta creada el ${formatDate(user.createdAt)}',
                    style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                  ),
                ],
              ),
              if (busy) const LinearProgressIndicator(),
              if (state.error case final error?) MessageBanner(error),
            ],
          );
        },
      );
}

enum _Action { pick, remove }

/// Imagen de fondo: 3:1, entre 120 y 200 px de alto. Sin imagen (o si no
/// carga), un degradado con los colores del tema.
class _Banner extends StatelessWidget {
  const _Banner({required this.url});

  final String? url;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final placeholder = DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [scheme.primaryContainer, scheme.secondaryContainer],
        ),
      ),
    );

    return LayoutBuilder(
      builder: (context, constraints) => ClipRRect(
        borderRadius: BorderRadius.circular(20),
        child: SizedBox(
          width: double.infinity,
          height: (constraints.maxWidth / 3).clamp(120, 200),
          child: switch (url) {
            final url? => Image.network(
                url,
                fit: BoxFit.cover,
                errorBuilder: (_, _, _) => placeholder,
                frameBuilder: (_, child, frame, sync) => sync || frame != null ? child : placeholder,
              ),
            null => placeholder,
          },
        ),
      ),
    );
  }
}

class _EditButton extends StatelessWidget {
  const _EditButton({required this.tooltip, required this.onPressed});

  final String tooltip;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) => IconButton.filledTonal(
        tooltip: tooltip,
        onPressed: onPressed,
        visualDensity: VisualDensity.compact,
        icon: const Icon(Icons.photo_camera_outlined, size: 20),
      );
}
