import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_top_bar.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart' show FailureView, errorMessage;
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

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppTopBar(title: widget.title),
    body: FutureBuilder(
      future: _detail,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(
          message: errorMessage(error!),
          onRetry: () => setState(() => _detail = _load()),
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
