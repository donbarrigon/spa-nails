import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import '../../components/app_top_bar.dart';
import '../../core/app_links.dart';
import '../../core/deps.dart';
import '../dashboard/widgets/dashboard_views.dart';
import '../messages/chat_widgets.dart';

/// La campana: avisos de citas y del spa. Tocar uno lo marca leído y abre
/// su pantalla.
class NotificationsPage extends StatefulWidget {
  const NotificationsPage({super.key});

  @override
  State<NotificationsPage> createState() => _NotificationsPageState();
}

class _NotificationsPageState extends State<NotificationsPage> {
  late final _deps = AppDeps.of(context);

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _deps.live.refreshInbox());
  }

  Future<void> _open(AppNotification notification) async {
    final navigator = Navigator.of(context, rootNavigator: true);
    await _deps.live.markNotificationRead(notification);
    await openAppLink(_deps, navigator, notification.link);
  }

  Future<void> _markAll() async {
    try {
      await _deps.notificationsApi.markAllRead();
    } on Exception catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    }
    await _deps.live.refreshInbox();
  }

  static IconData _icon(String kind) => switch (kind) {
    final k when k.startsWith('appointment') => Icons.event_outlined,
    final k when k.startsWith('message') => Icons.chat_bubble_outline,
    final k when k.startsWith('promotion') => Icons.local_offer_outlined,
    final k when k.startsWith('account') => Icons.receipt_long_outlined,
    _ => Icons.notifications_outlined,
  };

  @override
  Widget build(BuildContext context) => ValueListenableBuilder(
    valueListenable: _deps.live.inbox,
    builder: (context, inbox, _) {
      final text = Theme.of(context).textTheme;
      return Scaffold(
        appBar: AppTopBar(
          title: 'Avisos',
          showMenu: true,
          actions: [
            if (inbox.unread > 0)
              IconButton(tooltip: 'Marcar todo como leído', icon: const Icon(Icons.done_all), onPressed: _markAll),
          ],
        ),
        body: RefreshIndicator(
          onRefresh: _deps.live.refreshInbox,
          child: inbox.notifications.isEmpty
              ? ListView(
                  children: const [
                    Padding(
                      padding: EdgeInsets.all(32),
                      child: EmptyView(icon: Icons.notifications_none, message: 'No tienes avisos.'),
                    ),
                  ],
                )
              : ListView.separated(
                  itemCount: inbox.notifications.length,
                  separatorBuilder: (_, _) => const Divider(height: 1),
                  itemBuilder: (context, i) {
                    final n = inbox.notifications[i];
                    return ListTile(
                      leading: CircleAvatar(child: Icon(_icon(n.kind))),
                      title: Text(
                        n.title,
                        style: n.isRead ? null : text.titleMedium?.copyWith(fontWeight: FontWeight.w700),
                      ),
                      subtitle: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          if (n.body.isNotEmpty) Text(n.body),
                          Text(messageTime(n.createdAt), style: text.labelSmall),
                        ],
                      ),
                      isThreeLine: n.body.isNotEmpty,
                      trailing: n.isRead ? null : const UnreadBadge(1),
                      onTap: () => _open(n),
                    );
                  },
                ),
        ),
      );
    },
  );
}
