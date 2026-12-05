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

final class EditorPublished extends EditorEvent {
  const EditorPublished();
}

final class EditorUnpublished extends EditorEvent {
  const EditorUnpublished();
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
enum EditorAction { saving, publishing, unpublishing, deleting }

final class EditorReady extends EditorState {
  const EditorReady({
    required this.service,
    required this.extras,
    required this.others,
    this.action,
    this.error,
    this.fields = const {},
    this.notice,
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

  /// Ya está en la papelera: la pantalla se cierra.
  final bool deleted;

  bool get busy => action != null;

  EditorReady copyWith({
    Service? service,
    EditorAction? action,
    String? error,
    Map<String, String> fields = const {},
    String? notice,
    bool deleted = false,
  }) => EditorReady(
    service: service ?? this.service,
    extras: extras,
    others: others,
    action: action,
    error: error,
    fields: fields,
    notice: notice,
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

    final (action, notice, run) = switch (event) {
      EditorSaved(:final draft) => (
        EditorAction.saving,
        'Borrador guardado.',
        () => id == null ? _api.createService(draft) : _api.updateService(id, draft),
      ),
      EditorPublished() => (EditorAction.publishing, 'Publicado: los clientes ya lo ven.', () => _api.publish(id!)),
      EditorUnpublished() => (EditorAction.unpublishing, 'Quitado del catálogo.', () => _api.unpublish(id!)),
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
      yield ready.copyWith(service: service, notice: notice, deleted: event is EditorDeleted);
    } on ApiException catch (e) {
      yield ready.copyWith(error: ApiErrors.of(e), fields: e.fields);
    } on Object catch (e) {
      yield ready.copyWith(error: errorMessage(e));
    }
  }
}
