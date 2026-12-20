import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../core/deps.dart';
import '../../catalog/service_detail_view.dart';
import '../widgets/dashboard_views.dart';

/// El último borrador guardado de un servicio, como lo verá el cliente
/// cuando se publique: las mismas secciones que la página pública.
class ServicePreviewPage extends StatefulWidget {
  const ServicePreviewPage({super.key, required this.serviceId});

  final String serviceId;

  @override
  State<ServicePreviewPage> createState() => _ServicePreviewPageState();
}

class _ServicePreviewPageState extends State<ServicePreviewPage> {
  late Future<ServiceDetail> _detail = _load();

  Future<ServiceDetail> _load() => AppDeps.of(context).catalogAdminApi.preview(widget.serviceId);

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Vista previa'),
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
          banner: const MessageBanner(
            'Vista previa del borrador. Los clientes todavía no ven estos cambios.',
            tone: MessageTone.info,
          ),
        ),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );
}
