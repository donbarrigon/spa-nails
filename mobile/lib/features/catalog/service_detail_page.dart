import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_button.dart';
import '../../components/app_top_bar.dart';
import '../../core/deps.dart';
import '../../core/router.dart';
import '../booking/booking_page.dart';
import '../dashboard/widgets/dashboard_views.dart' show FailureView, currentUser, errorMessage, showMessage;
import 'service_detail_view.dart';

/// Detalle público de un servicio: secciones, extras con su precio y
/// recomendados. [title] se muestra mientras carga.
class ServiceDetailPage extends StatefulWidget {
  const ServiceDetailPage({super.key, required this.serviceId, this.title = 'Servicio'});

  final String serviceId;
  final String title;

  @override
  State<ServiceDetailPage> createState() => _ServiceDetailPageState();
}

class _ServiceDetailPageState extends State<ServiceDetailPage> {
  late Future<ServiceDetail> _detail = _load();

  Future<ServiceDetail> _load() => AppDeps.of(context).catalogApi.service(widget.serviceId);

  /// Reservar pide sesión: sin ella, primero el login.
  Future<void> _book() async {
    final user = currentUser(context);
    if (user == null) return Routes.toLogin(context);
    final booked = await BookingPage.open(context, serviceId: widget.serviceId, person: user.name.split(' ').first);
    if (booked != null && mounted) {
      showMessage(context, 'Tu cita quedó apartada. Puedes verla en Mis citas.');
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppTopBar(title: widget.title),
    bottomNavigationBar: SafeArea(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 12),
        child: AppButton(label: 'Reservar', icon: Icons.calendar_month_outlined, onPressed: _book),
      ),
    ),
    body: FutureBuilder(
      future: _detail,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(
          message: errorMessage(error!),
          onRetry: () => setState(() {
            _detail = _load();
          }),
        ),
        AsyncSnapshot(:final data?) => ServiceDetailView(
          data,
          onRecommended: (card) => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => ServiceDetailPage(serviceId: card.id, title: card.name),
            ),
          ),
        ),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );
}
