import 'package:flutter/material.dart';

/// Foto de perfil en un círculo. Sin foto (o si no carga) muestra las
/// iniciales del nombre.
class UserAvatar extends StatelessWidget {
  const UserAvatar({super.key, required this.name, this.imageUrl, this.size = 56});

  final String name;

  /// URL completa de la foto; `null` = sin foto.
  final String? imageUrl;
  final double size;

  static String initials(String name) {
    final words = name.trim().split(RegExp(r'\s+')).where((w) => w.isNotEmpty);
    return words.take(2).map((w) => w.characters.first.toUpperCase()).join();
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return CircleAvatar(
      radius: size / 2,
      backgroundColor: scheme.primaryContainer,
      foregroundColor: scheme.onPrimaryContainer,
      // Encima de las iniciales; si falla al cargar, quedan las iniciales.
      foregroundImage: switch (imageUrl) {
        final url? => NetworkImage(url),
        null => null,
      },
      onForegroundImageError: imageUrl == null ? null : (_, _) {},
      child: Text(
        initials(name),
        style: Theme.of(context).textTheme.titleMedium?.copyWith(
              color: scheme.onPrimaryContainer,
              fontSize: size * 0.36,
            ),
      ),
    );
  }
}
