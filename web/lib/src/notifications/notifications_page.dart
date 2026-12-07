import 'dart:async';

import 'package:client/client.dart';
import 'package:shared/shared.dart';
import 'package:web/web.dart' as web;

import '../components/app_button.dart';
import '../components/message_banner.dart';
import '../components/snack_bar.dart';
import '../core/page.dart';
import '../inbox/inbox.dart';

/// La campana (`/notifications`): los avisos, tocar uno lo marca leído y
/// abre su página; y activar los avisos del navegador.
void initNotificationsPage() {
  final root = query('#notifications');
  if (root == null) return;
  unawaited(_NotificationsPage(root).start());
}

final class _NotificationsPage {
  _NotificationsPage(this.root) : _error = MessageBanner.byId('notifications-error');

  final web.Element root;
  final MessageBanner _error;
  late final _readAll = query('#notifications-read-all')!;

  Future<void> start() async {
    _offerPush();
    _readAll.onClick.listen((_) async {
      try {
        await notificationsApi.markAllRead();
        await _load();
      } on ApiException catch (e) {
        showSnackBar(ApiErrors.of(e));
      }
    });
    await _load();
  }

  void _offerPush() {
    final offer = query('#push-offer', root)!;
    offer.toggleAttribute('hidden', pushPermission != 'default');
    final button = AppButton(query('#push-enable', root)!);
    query('#push-enable', root)!.onClick.listen((_) async {
      button.loading = true;
      try {
        final ok = await enablePush();
        showSnackBar(ok ? 'Listo: te avisaremos aquí.' : 'No se activaron los avisos del navegador.');
      } on Object {
        showSnackBar('No se activaron los avisos del navegador.');
      } finally {
        button.loading = false;
        offer.toggleAttribute('hidden', pushPermission != 'default');
      }
    });
  }

  Future<void> _load() async {
    try {
      final inbox = await notificationsApi.inbox();
      showBadges(inbox);
      _render(inbox);
      _error.message = null;
    } on ApiException catch (e) {
      _error.message = ApiErrors.of(e);
    } finally {
      query('#notifications-loading', root)?.remove();
    }
  }

  void _render(Inbox inbox) {
    _readAll.toggleAttribute('hidden', inbox.unread == 0);
    final list = query('#notifications-list', root)!..textContent = '';
    if (inbox.notifications.isEmpty) {
      list.append(element('p', className: 'text-body-large text-variant', text: 'No tienes avisos.'));
      return;
    }
    for (final n in inbox.notifications) {
      final tile = element('button', className: 'card notification-tile${n.isRead ? '' : ' notification-tile--unread'}')
        ..setAttribute('type', 'button');
      final text = element('span', className: 'notification-tile__text')
        ..append(element('span', className: 'text-title-medium', text: n.title));
      if (n.body.isNotEmpty) text.append(element('span', className: 'text-body-medium', text: n.body));
      text.append(element('span', className: 'text-body-small text-variant', text: shortTime(n.createdAt)));
      tile.append(text);
      if (!n.isRead) tile.append(element('span', className: 'unread-badge', text: '1'));
      tile.onClick.listen((_) async {
        if (!n.isRead) await notificationsApi.markRead(n.id).catchError((Object _) {});
        go(n.link.isEmpty ? '/notifications' : n.link);
      });
      list.append(tile);
    }
  }
}
