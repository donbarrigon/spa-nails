import '../api_exception.dart';
import '../profile_api.dart' show ProfileImage;
import 'api_errors.dart';

/// Errores de las rutas de perfil y cuenta: los de un campo van a ese campo y
/// el resto, como mensaje general.
abstract final class ProfileErrors {
  static const imageTypes = 'Usa una imagen JPG, PNG o WebP.';

  /// `(mensaje general, errores por campo)`.
  static (String?, Map<String, String>) of(ApiException e) {
    if (e.status == 413) return ('La imagen es demasiado grande.', const {});
    // El avatar y el banner no tienen un campo de formulario donde mostrarse.
    for (final image in ProfileImage.values) {
      if (e.fields[image.field] case final message?) return (message, const {});
    }
    if (e.fields.isNotEmpty) return (null, e.fields);
    return (ApiErrors.of(e), const {});
  }
}
