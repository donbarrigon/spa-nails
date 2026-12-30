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
import '../features/dashboard/accounts/sales_page.dart';
import '../features/dashboard/agenda/agenda_page.dart';
import '../features/dashboard/catalog/catalog_page.dart';
import '../features/dashboard/closures/closures_page.dart';
import '../features/dashboard/products/products_page.dart';
import '../features/dashboard/promotions/discount_codes_page.dart';
import '../features/dashboard/promotions/promotions_page.dart';
import '../features/dashboard/inventory/inventory_page.dart';
import '../features/dashboard/purchases/purchases_page.dart';
import '../features/dashboard/purchases/suppliers_page.dart';
import '../features/dashboard/extras/extras_page.dart';
import '../features/dashboard/settings/booking_settings_page.dart';
import '../features/dashboard/staff/staff_page.dart';
import '../features/dashboard/supplies/supplies_page.dart';
import '../features/dashboard/trash/trash_page.dart';
import '../features/home/home_page.dart';
import '../features/messages/conversations_page.dart';
import '../features/notifications/notifications_page.dart';
import '../features/profile/profile_page.dart';
import 'app_drawer.dart';
import 'shell_controller.dart';

/// Grupos desplegables del dashboard, en el orden del menú. Uno sin secciones
/// visibles no sale.
enum DashboardGroup {
  spa('Spa', Icons.spa_outlined),
  store('Tienda', Icons.storefront_outlined),
  people('Recursos humanos', Icons.groups_outlined),
  administration('Administración', Icons.admin_panel_settings_outlined);

  const DashboardGroup(this.label, this.icon);

  final String label;
  final IconData icon;
}

/// Secciones del menú lateral. Las del dashboard van en su [DashboardGroup] y
/// solo las ve quien tiene alguno de sus permisos.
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
  agenda('Agenda', Icons.event_note_outlined, group: DashboardGroup.spa, permissions: ['appointments.viewAny']),
  catalog('Servicios', Icons.design_services_outlined, group: DashboardGroup.spa, permissions: ['services.viewAny']),
  extras('Extras', Icons.add_circle_outline, group: DashboardGroup.spa, permissions: ['extras.viewAny']),
  closures('Cierres', Icons.event_busy_outlined, group: DashboardGroup.spa, permissions: ['closures.viewAny']),
  supplies(
    'Insumos',
    Icons.sanitizer_outlined,
    group: DashboardGroup.spa,
    permissions: ['internal_orders.viewAny', 'internal_orders.create', 'containers.viewAny'],
  ),

  sales(
    'Vender',
    Icons.add_shopping_cart,
    group: DashboardGroup.store,
    permissions: ['accounts.create', 'accounts.update'],
  ),
  products('Productos', Icons.sell_outlined, group: DashboardGroup.store, permissions: ['products.viewAny']),
  inventory(
    'Inventario',
    Icons.inventory_2_outlined,
    group: DashboardGroup.store,
    permissions: ['stock_movements.viewAny'],
  ),
  purchases(
    'Compras',
    Icons.receipt_outlined,
    group: DashboardGroup.store,
    permissions: ['purchases.viewAny', 'purchases.create'],
  ),
  suppliers(
    'Proveedores',
    Icons.local_shipping_outlined,
    group: DashboardGroup.store,
    permissions: ['suppliers.viewAny'],
  ),

  staff('Personal', Icons.badge_outlined, group: DashboardGroup.people, permissions: ['users.viewAny']),

  /// También la ve el personal, sin permisos: las cuentas de sus citas.
  accounts(
    'Cuentas',
    Icons.point_of_sale_outlined,
    group: DashboardGroup.administration,
    permissions: ['accounts.viewAny'],
  ),
  promotions(
    'Promociones',
    Icons.local_offer_outlined,
    group: DashboardGroup.administration,
    permissions: ['promotions.viewAny'],
  ),
  codes(
    'Códigos',
    Icons.confirmation_number_outlined,
    group: DashboardGroup.administration,
    permissions: ['discount_codes.viewAny'],
  ),
  settings('Configuración', Icons.tune, group: DashboardGroup.administration, permissions: ['settings.view']),

  /// Quien puede recuperar algo de ella.
  trash(
    'Papelera',
    Icons.delete_outline,
    group: DashboardGroup.administration,
    permissions: [
      'services.restore',
      'extras.restore',
      'users.restore',
      'closures.restore',
      'time_offs.restore',
      'promotions.restore',
      'discount_codes.restore',
      'products.restore',
      'suppliers.restore',
      'purchase_orders.restore',
      'purchases.restore',
      'internal_orders.restore',
      'containers.restore',
    ],
  );

  const AppSection(this.label, this.icon, {this.group, this.permissions = const []});

  final String label;
  final IconData icon;

  /// El grupo del menú; `null` = no es del dashboard.
  final DashboardGroup? group;

  /// Alguno de estos permisos la muestra.
  final List<String> permissions;

  bool get inDashboard => group != null;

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
        AppSection.sales => const SalesPage(),
        AppSection.products => const ProductsPage(),
        AppSection.inventory => const InventoryPage(),
        AppSection.purchases => const PurchasesPage(),
        AppSection.suppliers => const SuppliersPage(),
        AppSection.supplies => const SuppliesPage(),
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
