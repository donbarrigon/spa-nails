import 'package:client/client.dart';
import 'package:flutter/widgets.dart';

import 'google_auth.dart';
import 'session_storage.dart';

/// Servicios de la app, disponibles para crear los blocs: `AppDeps.of(context)`.
class AppDeps extends InheritedWidget {
  const AppDeps({
    super.key,
    required this.api,
    required this.userApi,
    required this.profileApi,
    required this.catalogApi,
    required this.catalogAdminApi,
    required this.trashApi,
    required this.bookingApi,
    required this.agendaAdminApi,
    required this.google,
    required this.sessionStorage,
    required super.child,
  });

  final ApiClient api;
  final UserApi userApi;
  final ProfileApi profileApi;

  /// Catálogo público, el que ve el cliente.
  final CatalogApi catalogApi;

  /// Catálogo del dashboard: borradores, publicación y extras.
  final CatalogAdminApi catalogAdminApi;
  final TrashApi trashApi;

  /// Reservar y "Mis citas".
  final BookingApi bookingApi;

  /// Agenda del dashboard: citas, personal, bloqueos, cierres y configuración.
  final AgendaAdminApi agendaAdminApi;
  final GoogleAuth google;
  final SessionStorage sessionStorage;

  static AppDeps of(BuildContext context) => context.getInheritedWidgetOfExactType<AppDeps>()!;

  @override
  bool updateShouldNotify(AppDeps oldWidget) => false;
}
