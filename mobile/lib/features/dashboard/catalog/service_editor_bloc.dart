import 'dart:typed_data';

import 'package:client/client.dart';
import 'package:shared/shared.dart';

import '../../../core/bloc/bloc.dart';
import '../widgets/dashboard_views.dart';

sealed class EditorEvent {
  const EditorEvent();
}

final class EditorStarted extends EditorEvent {
  const EditorStarted();
}

/// Guarda el borrador: crea el servicio si todavía no existe.
final class EditorSaved extends EditorEvent {
  const EditorSaved(this.draft);

  final ServiceContent draft;
}

/// Publica el servicio. Con [draft] lo guarda antes (y lo crea si no
/// existe): se publica lo que está en el formulario. Sin él, el último
/// borrador guardado.
final class EditorPublished extends EditorEvent {
  const EditorPublished([this.draft]);

  final ServiceContent? draft;
}

final class EditorUnpublished extends EditorEvent {
  const EditorUnpublished();
}

/// Sube una imagen al borrador. El servicio ya debe existir.
final class EditorImageUploaded extends EditorEvent {
  const EditorImageUploaded(this.slot, this.bytes, this.filename);

  final ServiceImage slot;
  final Uint8List bytes;
  final String filename;
}

/// Quita una imagen del borrador.
final class EditorImageRemoved extends EditorEvent {
  const EditorImageRemoved(this.slot);

  final ServiceImage slot;
}

/// Manda el servicio a la papelera.
final class EditorDeleted extends EditorEvent {
  const EditorDeleted();
}

sealed class EditorState {
  const EditorState();
}

final class EditorLoading extends EditorState {
  const EditorLoading();
}

final class EditorFailed extends EditorState {
  const EditorFailed(this.message);

  final String message;
}

/// Lo que se hace con el servicio en este momento.
enum EditorAction { saving, publishing, unpublishing, deleting, uploading }

final class EditorReady extends EditorState {
  const EditorReady({
    required this.service,
    required this.extras,
    required this.others,
    this.action,
    this.error,
    this.fields = const {},
    this.notice,
    this.saved = false,
    this.deleted = false,
  });

  /// `null` hasta que se guarda por primera vez.
  final Service? service;

  /// Extras del catálogo para marcar los que ofrece el servicio.
  final List<Extra> extras;

  /// Los demás servicios, para recomendarlos.
  final List<Service> others;
  final EditorAction? action;
  final String? error;

  /// Error de cada campo con su ruta del backend, ej. `sections.2.steps`.
  final Map<String, String> fields;

  /// Aviso de que la acción salió bien ("Borrador guardado").
  final String? notice;

  /// Lo del formulario se acaba de guardar en el borrador.
  final bool saved;

  /// Ya está en la papelera: la pantalla se cierra.
  final bool deleted;

  bool get busy => action != null;

  EditorReady copyWith({
    Service? service,
    EditorAction? action,
    String? error,
    Map<String, String> fields = const {},
    String? notice,
    bool saved = false,
    bool deleted = false,
  }) => EditorReady(
    service: service ?? this.service,
    extras: extras,
    others: others,
    action: action,
    error: error,
    fields: fields,
    notice: notice,
    saved: saved,
    deleted: deleted,
  );
}

/// Datos y acciones del editor. Lo que se escribe vive en la pantalla; aquí
/// solo lo que va y viene del backend.
class ServiceEditorBloc extends Bloc<EditorEvent, EditorState> {
  ServiceEditorBloc(this._api, {required this.serviceId, required this.canViewExtras}) : super(const EditorLoading()) {
    add(const EditorStarted());
  }

  final CatalogAdminApi _api;
  final String? serviceId;

  /// Sin `extras.viewAny` no se cargan los extras: se conservan los que ya tenía.
  final bool canViewExtras;

  @override
  Stream<EditorState> mapEventToState(EditorEvent event) async* {
    if (event is EditorStarted) {
      yield const EditorLoading();
      try {
        final services = await _api.services();
        final extras = canViewExtras ? await _api.extras() : <Extra>[];
        final service = serviceId == null ? null : services.where((s) => s.id == serviceId).firstOrNull;
        if (serviceId != null && service == null) {
          yield const EditorFailed('Este servicio ya no existe.');
          return;
        }
        yield EditorReady(service: service, extras: extras, others: [...services.where((s) => s.id != serviceId)]);
      } on Object catch (e) {
        yield EditorFailed(errorMessage(e));
      }
      return;
    }

    final ready = state;
    if (ready is! EditorReady || ready.busy) return;
    final id = ready.service?.id;

    /// Guardado antes de que fallara la publicación: la pantalla debe saber
    /// que ya existe, o el próximo guardado lo crearía otra vez.
    Service? saved;

    final (action, notice, run) = switch (event) {
      EditorSaved(:final draft) => (
        EditorAction.saving,
        'Borrador guardado.',
        () => id == null ? _api.createService(draft) : _api.updateService(id, draft),
      ),
      EditorPublished(:final draft) => (
        EditorAction.publishing,
        'Publicado: los clientes ya lo ven.',
        () async {
          if (draft != null) saved = await (id == null ? _api.createService(draft) : _api.updateService(id, draft));
          return _api.publish(saved?.id ?? id!);
        },
      ),
      EditorUnpublished() => (EditorAction.unpublishing, 'Quitado del catálogo.', () => _api.unpublish(id!)),
      EditorImageUploaded(:final slot, :final bytes, :final filename) => (
        EditorAction.uploading,
        'Imagen guardada en el borrador. Los clientes la ven al publicar.',
        () => _api.uploadImage(id!, slot, bytes, filename),
      ),
      EditorImageRemoved(:final slot) => (
        EditorAction.uploading,
        'Imagen quitada del borrador.',
        () => _api.deleteImage(id!, slot),
      ),
      EditorDeleted() => (
        EditorAction.deleting,
        'Enviado a la papelera.',
        () async {
          await _api.deleteService(id!);
          return null;
        },
      ),
      EditorStarted() => throw StateError('unreachable'),
    };

    yield ready.copyWith(action: action);
    try {
      final service = await run();
      yield ready.copyWith(
        service: service,
        notice: notice,
        saved: event is EditorSaved || (event is EditorPublished && event.draft != null),
        deleted: event is EditorDeleted,
      );
    } on ApiException catch (e) {
      yield ready.copyWith(service: saved, error: ApiErrors.of(e), fields: e.fields);
    } on Object catch (e) {
      yield ready.copyWith(service: saved, error: errorMessage(e));
    }
  }
}
