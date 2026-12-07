import 'package:flutter/material.dart';

import '../core/bloc/bloc_provider.dart';
import '../core/bloc/bloc_widgets.dart';
import '../core/deps.dart';
import '../core/layout.dart';

import 'package:shared/shared.dart';

import '../features/accounts/my_accounts_page.dart';
import '../features/appointments/my_appointments_page.dart';
import '../features/auth/session/session_bloc.dart';
import '../features/catalog/services_page.dart';
import '../features/dashboard/accounts/accounts_page.dart';
import '../features/dashboard/agenda/agenda_page.dart';
import '../features/dashboard/catalog/catalog_page.dart';
import '../features/dashboard/closures/closures_page.dart';
import '../features/dashboard/promotions/discount_codes_page.dart';
import '../features/dashboard/promotions/promotions_page.dart';
import '../features/dashboard/extras/extras_page.dart';
import '../features/dashboard/settings/booking_settings_page.dart';
import '../features/dashboard/staff/staff_page.dart';
import '../features/dashboard/trash/trash_page.dart';
import '../features/home/home_page.dart';
import '../features/messages/conversations_page.dart';
import '../features/notifications/notifications_page.dart';
import '../features/profile/profile_page.dart';
import 'app_drawer.dart';
import 'shell_controller.dart';

/// Secciones del menú lateral. Las del dashboard van dentro del grupo
/// desplegable "Dashboard" y solo las ve quien tiene alguno de sus permisos.
enum AppSection {
  home('Inicio', Icons.home_outlined),

  /// El catálogo público: con o sin sesión.
  services('Servicios', Icons.spa_outlined),

  /// Solo con sesión.
  appointments('Mis citas', Icons.calendar_month_outlined),

  /// Solo con sesión: sus cuentas y el saldo a favor.
  myAccounts('Mis cuentas', Icons.receipt_long_outlined),

  /// Solo con sesión: el chat con el spa, grupos y (personal) clientes.
  messages('Mensajes', Icons.forum_outlined),

  /// Solo con sesión: la campana.
  notifications('Avisos', Icons.notifications_outlined),

  /// Solo con sesión.
  profile('Mi perfil', Icons.person_outline),

  /// También la ve el personal, sin permisos: sus propias citas.
  agenda('Agenda', Icons.event_note_outlined, permissions: ['appointments.viewAny']),

  /// También la ve el personal, sin permisos: las cuentas de sus citas.
  accounts('Cuentas', Icons.point_of_sale_outlined, permissions: ['accounts.viewAny']),
  catalog('Catálogo', Icons.design_services_outlined, permissions: ['services.viewAny']),
  extras('Extras', Icons.add_circle_outline, permissions: ['extras.viewAny']),
  staff('Personal', Icons.badge_outlined, permissions: ['users.viewAny']),
  closures('Cierres', Icons.event_busy_outlined, permissions: ['closures.viewAny']),
  promotions('Promociones', Icons.local_offer_outlined, permissions: ['promotions.viewAny']),
  codes('Códigos', Icons.confirmation_number_outlined, permissions: ['discount_codes.viewAny']),
  settings('Configuración', Icons.tune, permissions: ['settings.view']),

  /// Quien puede recuperar algo de ella.
  trash(
    'Papelera',
    Icons.delete_outline,
    permissions: [
      'services.restore',
      'extras.restore',
      'users.restore',
      'closures.restore',
      'time_offs.restore',
      'promotions.restore',
      'discount_codes.restore',
    ],
  );

  const AppSection(this.label, this.icon, {this.permissions = const []});

  final String label;
  final IconData icon;

  /// Alguno de estos permisos la muestra; vacío = no es del dashboard.
  final List<String> permissions;

  bool get inDashboard => permissions.isNotEmpty;

  bool visibleTo(SessionUser? user) => switch (this) {
    home || services => true,
    profile || appointments || myAccounts || messages || notifications => user != null,
    agenda || accounts => user != null && (user.isEmployee || permissions.any(user.can)),
    _ => user != null && permissions.any(user.can),
  };
}

/// Marco de la app. En celular y tablet el menú se abre con la hamburguesa;
/// en escritorio queda fijo a la izquierda.
class AppShell extends StatefulWidget {
  const AppShell({super.key});

  @override
  State<AppShell> createState() => _AppShellState();
}

class _AppShellState extends State<AppShell> {
  @override
  Widget build(BuildContext context) {
    final shell = AppDeps.of(context).shell;
    return ListenableBuilder(listenable: shell, builder: (context, _) => _build(context, shell));
  }

  Widget _build(BuildContext context, ShellController shell) => BlocBuilder<SessionState>(
    bloc: BlocProvider.of<SessionBloc>(context),
    builder: (context, state) {
      // Al cerrar sesión, o sin el permiso de la sección, se vuelve a Inicio.
      final user = state is SessionActive ? state.user : null;
      final section = shell.value.visibleTo(user) ? shell.value : AppSection.home;
      final drawer = AppDrawer(
        selected: section,
        onSelected: shell.show,
        permanent: context.windowSize == WindowSize.expanded,
      );
      final page = switch (section) {
        AppSection.home => const HomePage(),
        AppSection.services => const ServicesPage(),
        AppSection.appointments => const MyAppointmentsPage(),
        AppSection.myAccounts => const MyAccountsPage(),
        AppSection.accounts => const AccountsPage(),
        AppSection.promotions => const PromotionsPage(),
        AppSection.codes => const DiscountCodesPage(),
        AppSection.messages => const ConversationsPage(),
        AppSection.notifications => const NotificationsPage(),
        AppSection.profile => const ProfilePage(),
        AppSection.agenda => AgendaPage(key: ValueKey(shell.agendaDay), day: shell.agendaDay),
        AppSection.staff => const StaffPage(),
        AppSection.closures => const ClosuresPage(),
        AppSection.settings => const BookingSettingsPage(),
        AppSection.catalog => const CatalogPage(),
        AppSection.extras => const ExtrasPage(),
        AppSection.trash => const TrashPage(),
      };

      if (context.windowSize == WindowSize.expanded) {
        return Scaffold(
          body: Row(
            children: [
              SizedBox(width: 300, child: drawer),
              const VerticalDivider(width: 1),
              Expanded(child: page),
            ],
          ),
        );
      }
      return Scaffold(drawer: drawer, body: page);
    },
  );
}
