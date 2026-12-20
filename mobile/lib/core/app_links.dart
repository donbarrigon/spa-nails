import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../features/accounts/my_accounts_page.dart';
import '../features/appointments/my_appointments_page.dart';
import '../features/dashboard/widgets/dashboard_views.dart';
import '../features/messages/conversation_page.dart';
import '../shell/app_shell.dart';
import 'deps.dart';

/// Abre la pantalla de un aviso: la conversación, la cita, la agenda en el
/// día de la cita o una sección del menú. [navigator] es el de la app.
Future<void> openAppLink(AppDeps deps, NavigatorState navigator, String link) async {
  final context = navigator.context;
  try {
    switch (AppLink.parse(link)) {
      case ConversationLink(:final id):
        if (deps.push.activeConversation == id) return;
        await ConversationPage.open(context, id);
      case MessagesLink():
        navigator.popUntil((route) => route.isFirst);
        deps.shell.show(AppSection.messages);
      case NotificationsLink():
        navigator.popUntil((route) => route.isFirst);
        deps.shell.show(AppSection.notifications);
      case ServicesLink():
        navigator.popUntil((route) => route.isFirst);
        deps.shell.show(AppSection.services);
      case SuppliesLink():
        navigator.popUntil((route) => route.isFirst);
        deps.shell.show(AppSection.supplies);
      case AppointmentLink(:final id):
        final appointment = await deps.bookingApi.appointment(id);
        await navigator.push(MaterialPageRoute<void>(builder: (_) => AppointmentDetailPage(appointment: appointment)));
      case AccountLink(:final id):
        final account = await deps.billingApi.account(id);
        await navigator.push(MaterialPageRoute<void>(builder: (_) => AccountDetailPage(account: account)));
      case StaffAppointmentLink(:final id):
        final appointment = await deps.agendaAdminApi.appointment(id);
        final local = toLocal(appointment.startsAt);
        navigator.popUntil((route) => route.isFirst);
        deps.shell.show(AppSection.agenda, agendaDay: DateTime(local.year, local.month, local.day));
      case UnknownLink():
        navigator.popUntil((route) => route.isFirst);
        deps.shell.show(AppSection.notifications);
    }
  } on ApiException catch (e) {
    if (context.mounted) showMessage(context, errorMessage(e));
  }
}
