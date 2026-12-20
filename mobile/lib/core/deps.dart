import 'package:client/client.dart';
import 'package:flutter/widgets.dart';

import '../shell/shell_controller.dart';
import 'google_auth.dart';
import 'live_updates.dart';
import 'push.dart';
import 'session_storage.dart';

/// Servicios de la app, disponibles para crear los blocs: `AppDeps.of(context)`.
class AppDeps extends InheritedWidget {
  AppDeps({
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
    ChatApi? chatApi,
    NotificationsApi? notificationsApi,
    BillingApi? billingApi,
    BillingAdminApi? billingAdminApi,
    StoreAdminApi? storeAdminApi,
    PushNotifications? push,
    LiveUpdates? live,
    ShellController? shell,
    required super.child,
  }) : chatApi = chatApi ?? ChatApi(api),
       billingApi = billingApi ?? BillingApi(api),
       billingAdminApi = billingAdminApi ?? BillingAdminApi(api),
       storeAdminApi = storeAdminApi ?? StoreAdminApi(api),
       notificationsApi = notificationsApi ?? NotificationsApi(api),
       push = push ?? PushNotifications(),
       shell = shell ?? ShellController() {
    this.live =
        live ?? LiveUpdates(api: api, chat: this.chatApi, notifications: this.notificationsApi, push: this.push);
  }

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

  /// "Mis cuentas", saldo a favor, pago en línea y promociones del cliente.
  final BillingApi billingApi;

  /// Cuentas, promociones y códigos del dashboard.
  final BillingAdminApi billingAdminApi;

  /// Productos de la tienda en el dashboard.
  final StoreAdminApi storeAdminApi;

  /// Mensajes: conversaciones, grupos y archivos.
  final ChatApi chatApi;

  /// Campana, dispositivos para push y configuración del servidor.
  final NotificationsApi notificationsApi;

  /// Avisos del sistema operativo (push y locales).
  final PushNotifications push;

  /// Lo que llega en vivo y los contadores de no leídos.
  late final LiveUpdates live;

  /// La sección del menú: los avisos la cambian al abrirse.
  final ShellController shell;

  static AppDeps of(BuildContext context) => context.getInheritedWidgetOfExactType<AppDeps>()!;

  @override
  bool updateShouldNotify(AppDeps oldWidget) => false;
}
