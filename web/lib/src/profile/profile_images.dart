import 'dart:js_interop';

import 'package:client/client.dart';
import 'package:web/web.dart' as web;

import '../components/message_banner.dart';
import '../components/snack_bar.dart';
import '../core/page.dart';

/// Tipos que acepta el backend (`.only(["jpg", "png", "webp"])`).
const _types = {'image/jpeg', 'image/png', 'image/webp'};

/// Foto y fondo del perfil en el resumen: cada botón de cámara abre un menú
/// para elegir otra imagen o quitar la actual.
void initProfileImages() {
  final root = query('[data-profile-images]');
  if (root == null) return;

  final menu = query('[data-menu]', root)! as web.HTMLElement;
  final input = query('[data-file]', root)! as web.HTMLInputElement;
  final progress = query('[data-progress]', root)!;
  final error = MessageBanner.byId('profile-images-error');
  final images = {
    ProfileImage.avatar: query('.user-avatar__image', root)! as web.HTMLImageElement,
    ProfileImage.banner: query('[data-image="banner"]', root)! as web.HTMLImageElement,
  };

  ProfileImage? current;
  web.Element? opener;

  // Si la imagen no carga queda lo de abajo: las iniciales o el degradado.
  for (final img in images.values) {
    img.onError.listen((_) => img.toggleAttribute('hidden', true));
  }

  void showImage(ProfileImage image, String url) {
    final img = images[image]!;
    if (url.isNotEmpty) img.src = url;
    img.toggleAttribute('hidden', url.isEmpty);
  }

  bool hasImage(ProfileImage image) => !images[image]!.hasAttribute('hidden');

  void closeMenu() {
    menu.toggleAttribute('hidden', true);
    opener?.setAttribute('aria-expanded', 'false');
    opener = null;
  }

  void openMenu(ProfileImage image, web.Element button) {
    current = image;
    opener = button..setAttribute('aria-expanded', 'true');
    final noun = image == ProfileImage.avatar ? 'foto' : 'imagen de fondo';
    query('[data-pick-label]', menu)!.textContent = hasImage(image) ? 'Cambiar $noun' : 'Elegir $noun';
    query('[data-remove-label]', menu)!.textContent = 'Quitar $noun';
    query('[data-action="remove"]', menu)!.toggleAttribute('hidden', !hasImage(image));
    query('[data-hint]', menu)!.textContent = 'JPG, PNG o WebP de hasta ${image.maxMb} MB';

    // Debajo del botón, sin salirse de la cabecera.
    final b = button.getBoundingClientRect();
    final r = root.getBoundingClientRect();
    final left = (b.left - r.left).clamp(0, (r.width - 240).clamp(0, double.infinity));
    menu.style
      ..top = '${b.bottom - r.top + 4}px'
      ..left = '${left}px';
    menu.toggleAttribute('hidden', false);
    (query('[role="menuitem"]', menu) as web.HTMLElement?)?.focus();
  }

  Future<void> run(Future<ApiResponse> Function() send, ProfileImage image, String success) async {
    root.setAttribute('aria-busy', 'true');
    progress.toggleAttribute('hidden', false);
    for (final b in queryAll('[data-image-menu]', root)) {
      b.toggleAttribute('disabled', true);
    }
    error.message = null;
    try {
      final user = (await send()).json;
      showImage(image, user[image.name] as String? ?? '');
      showSnackBar(success);
    } on ApiException catch (e) {
      error.message = ProfileErrors.of(e).$1 ?? AuthErrors.of(e);
    } finally {
      root.removeAttribute('aria-busy');
      progress.toggleAttribute('hidden', true);
      for (final b in queryAll('[data-image-menu]', root)) {
        b.toggleAttribute('disabled', false);
      }
    }
  }

  for (final button in queryAll('[data-image-menu]', root)) {
    final image = ProfileImage.values.byName(button.getAttribute('data-image-menu')!);
    button.onClick.listen((event) {
      event.stopPropagation();
      if (opener == button) return closeMenu();
      openMenu(image, button);
    });
  }

  query('[data-action="pick"]', menu)!.onClick.listen((_) {
    closeMenu();
    input
      ..value = ''
      ..click();
  });

  query('[data-action="remove"]', menu)!.onClick.listen((_) {
    final image = current!;
    closeMenu();
    run(
      () => api(image.path, method: 'DELETE'),
      image,
      image == ProfileImage.avatar ? 'Foto eliminada' : 'Imagen de fondo eliminada',
    );
  });

  input.onChange.listen((_) async {
    final image = current;
    final file = input.files?.item(0);
    if (image == null || file == null) return;

    // Lo mismo que revisa el backend, para avisar sin subir nada.
    if (!_types.contains(file.type)) {
      error.message = ProfileErrors.imageTypes;
      return;
    }
    if (file.size > image.maxMb * 1024 * 1024) {
      error.message = 'La imagen debe pesar menos de ${image.maxMb} MB.';
      return;
    }

    final bytes = (await file.arrayBuffer().toDart).toDart.asUint8List();
    await run(
      () => apiUpload(image.path, field: image.field, bytes: bytes, filename: file.name),
      image,
      image == ProfileImage.avatar ? 'Foto actualizada' : 'Imagen de fondo actualizada',
    );
  });

  // Se cierra al hacer clic afuera o con Escape.
  web.document.documentElement!.onClick.listen((event) {
    if (opener != null && !menu.contains(event.target as web.Node?)) closeMenu();
  });
  web.document.documentElement!.onKeyDown.listen((event) {
    if (event.key == 'Escape' && opener != null) {
      final button = opener as web.HTMLElement?;
      closeMenu();
      button?.focus();
    }
  });
}
