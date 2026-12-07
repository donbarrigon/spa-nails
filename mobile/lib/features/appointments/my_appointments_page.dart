import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_top_bar.dart';
import '../../components/page_body.dart';
import '../../core/deps.dart';
import '../booking/booking_page.dart';
import '../dashboard/widgets/dashboard_views.dart';
import 'appointment_widgets.dart';

/// Mis citas: las próximas (la más cercana primero) y las anteriores.
class MyAppointmentsPage extends StatefulWidget {
  const MyAppointmentsPage({super.key});

  @override
  State<MyAppointmentsPage> createState() => _MyAppointmentsPageState();
}

class _MyAppointmentsPageState extends State<MyAppointmentsPage> {
  late Future<List<Appointment>> _appointments = _load();

  Future<List<Appointment>> _load() => AppDeps.of(context).bookingApi.appointments();

  void _reload() => setState(() => _appointments = _load());

  Future<void> _book() async {
    final booked = await BookingPage.open(context, person: currentUser(context)?.name.split(' ').first ?? '');
    if (booked == null || !mounted) return;
    showMessage(context, 'Tu cita quedó apartada. La manicurista la confirma pronto.');
    _reload();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Mis citas', showMenu: true),
    floatingActionButton: FloatingActionButton.extended(
      icon: const Icon(Icons.add),
      label: const Text('Reservar'),
      onPressed: _book,
    ),
    body: FutureBuilder(
      future: _appointments,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
        AsyncSnapshot(data: []) => const EmptyView(
          icon: Icons.calendar_month_outlined,
          message: 'Todavía no tienes citas. Reserva la primera.',
        ),
        AsyncSnapshot(:final data?) => RefreshIndicator(onRefresh: () async => _reload(), child: _list(context, data)),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );

  Widget _list(BuildContext context, List<Appointment> all) {
    final now = DateTime.now();
    bool upcoming(Appointment a) =>
        a.endsAt.isAfter(now) &&
        const [AppointmentStatus.pending, AppointmentStatus.confirmed, AppointmentStatus.inProgress].contains(a.status);
    final next = all.where(upcoming).toList().reversed;
    final past = all.where((a) => !upcoming(a));
    final text = Theme.of(context).textTheme;

    return PageBody(
      spacing: 12,
      children: [
        Text('Próximas', style: text.titleLarge),
        if (next.isEmpty) Text('No tienes citas por delante.', style: text.bodyLarge),
        for (final a in next) _AppointmentCard(a),
        if (past.isNotEmpty) ...[
          const SizedBox(height: 8),
          Text('Anteriores', style: text.titleLarge),
          for (final a in past) _AppointmentCard(a),
        ],
        const SizedBox(height: 64),
      ],
    );
  }
}

class _AppointmentCard extends StatelessWidget {
  const _AppointmentCard(this.appointment);

  final Appointment appointment;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () =>
            Navigator.of(context)
                .push(MaterialPageRoute<void>(builder: (_) => AppointmentDetailPage(appointment: appointment))),
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            spacing: 8,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(formatLongDay(appointment.startsAt), style: text.titleMedium),
                        Text('${formatClock(appointment.startsAt)} – ${formatClock(appointment.endsAt)}'),
                      ],
                    ),
                  ),
                  AppointmentStatusChip(appointment.status),
                ],
              ),
              for (final item in appointment.items)
                Text('${item.serviceName} · ${item.personName} con ${item.employeeName}', style: text.bodyMedium),
              Text(formatMoney(appointment.total), style: text.titleMedium),
            ],
          ),
        ),
      ),
    );
  }
}

/// El detalle de una cita del cliente.
class AppointmentDetailPage extends StatelessWidget {
  const AppointmentDetailPage({super.key, required this.appointment});

  final Appointment appointment;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return Scaffold(
      appBar: const AppTopBar(title: 'Tu cita'),
      body: PageBody(
        children: [
          Card(
            margin: EdgeInsets.zero,
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 8,
                children: [
                  Text(formatLongDay(appointment.startsAt), style: text.headlineSmall),
                  Text('${formatClock(appointment.startsAt)} – ${formatClock(appointment.endsAt)}'),
                  AppointmentStatusChip(appointment.status),
                  if (appointment.status == AppointmentStatus.pending)
                    const Text('Tu horario ya está apartado. Te avisamos cuando la manicurista confirme.'),
                ],
              ),
            ),
          ),
          for (final item in appointment.items)
            Card(
              margin: EdgeInsets.zero,
              child: Padding(padding: const EdgeInsets.all(16), child: AppointmentItemTile(item)),
            ),
          if (appointment.notes.isNotEmpty) Text('Notas: ${appointment.notes}'),
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text('Total', style: text.titleMedium),
              Text(formatMoney(appointment.total), style: text.titleLarge),
            ],
          ),
        ],
      ),
    );
  }
}
