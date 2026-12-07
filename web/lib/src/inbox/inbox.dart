import 'dart:async';
import 'dart:convert';
import 'dart:js_interop';
import 'dart:typed_data';

import 'package:client/client.dart';
import 'package:shared/shared.dart';
import 'package:web/web.dart' as web;

import '../core/page.dart';

/// Cliente de la API para el chat y la campana: el mismo sitio, la cookie de
/// sesión del navegador y el token CSRF.
final browserApi = ApiClient.browser(
  baseUrl: Uri.parse(web.window.location.origin),
  headers: {'x-csrf-token': csrfToken, 'accept': 'application/json'},
);

final chatApi = ChatApi(browserApi);
final notificationsApi = NotificationsApi(browserApi);

/// Llena los contadores de Mensajes y Avisos del menú.
void showBadges(Inbox inbox) {
  for (final badge in queryAll('[data-badge]')) {
    final count = badge.getAttribute('data-badge') == 'messages' ? inbox.unreadMessages : inbox.unread;
    badge
      ..textContent = count > 99 ? '99+' : '$count'
      ..toggleAttribute('hidden', count <= 0);
  }
}

/// En todas las páginas con sesión (el menú trae los contadores): los
/// contadores y, si ya dio permiso, renueva la suscripción de avisos.
Future<void> initInboxBadges() async {
  if (queryAll('[data-badge]').isEmpty) return;
  try {
    showBadges(await notificationsApi.inbox());
  } on ApiException {
    // Sin contadores la página sigue igual.
  }
  if (pushPermission == 'granted') unawaited(subscribePush().catchError((Object _) => false));
}

/// `granted`, `denied`, `default` o `unsupported` (sin Web Push).
String get pushPermission {
  if (!_pushSupported) return 'unsupported';
  return web.Notification.permission;
}

bool get _pushSupported =>
    web.window.has('Notification') && web.window.navigator.has('serviceWorker') && web.window.has('PushManager');

extension on JSObject {
  /// `property in this` de JS: si el navegador tiene la API.
  bool has(String property) => _hasProperty(this, property.toJS);
}

@JS('Reflect.has')
external bool _hasProperty(JSObject target, JSString property);

/// Pide permiso (con un toque del usuario), registra el service worker y
/// guarda la suscripción en el backend. `true` si quedó activa.
Future<bool> enablePush() async {
  if (!_pushSupported) return false;
  final permission = (await web.Notification.requestPermission().toDart).toDart;
  if (permission != 'granted') return false;
  return subscribePush();
}

Future<bool> subscribePush() async {
  if (!_pushSupported) return false;
  final config = await notificationsApi.config();
  if (config.webPushPublicKey.isEmpty) return false;
  final registration = await web.window.navigator.serviceWorker.register('/sw.js'.toJS).toDart;
  await web.window.navigator.serviceWorker.ready.toDart;
  final manager = registration.pushManager;
  final subscription =
      await manager.getSubscription().toDart ??
      await manager
          .subscribe(
            web.PushSubscriptionOptionsInit(
              userVisibleOnly: true,
              applicationServerKey: _base64Url(config.webPushPublicKey).toJS,
            ),
          )
          .toDart;
  String key(String name) {
    final buffer = subscription.getKey(name);
    if (buffer == null) return '';
    return base64Url.encode(buffer.toDart.asUint8List()).replaceAll('=', '');
  }

  await notificationsApi.subscribe(
    kind: 'webpush',
    endpoint: subscription.endpoint,
    p256dh: key('p256dh'),
    auth: key('auth'),
    platform: 'web',
  );
  return true;
}

/// Al cerrar sesión: este navegador deja de recibir los avisos de la cuenta.
Future<void> unsubscribePush() async {
  if (!_pushSupported || pushPermission != 'granted') return;
  try {
    final registration = await web.window.navigator.serviceWorker.getRegistration('/').toDart;
    final subscription = await registration?.pushManager.getSubscription().toDart;
    if (subscription == null) return;
    await notificationsApi.unsubscribe(subscription.endpoint);
    await subscription.unsubscribe().toDart;
  } on Object {
    // Igual se cierra la sesión: el backend borra las suscripciones vencidas.
  }
}

Uint8List _base64Url(String value) => base64Url.decode(value.padRight((value.length + 3) ~/ 4 * 4, '='));

/// Lo que llega en vivo por el WebSocket del backend; sin WebSocket, revisa
/// cada 30 s ([onResync]).
final class LiveInbox {
  LiveInbox({required this.userId, this.onMessage, this.onNotification, this.onResync});

  final String userId;
  final void Function(ChatMessage message)? onMessage;
  final void Function(AppNotification notification)? onNotification;
  final void Function()? onResync;

  RealtimeClient? _client;
  Timer? _poll;
  Timer? _debounce;

  Future<void> start() async {
    ClientConfig config;
    try {
      config = await notificationsApi.config();
    } on ApiException {
      config = const ClientConfig();
    }
    final realtime = config.realtime;
    if (realtime == null) {
      _poll = Timer.periodic(const Duration(seconds: 30), (_) {
        refreshBadges();
        onResync?.call();
      });
      return;
    }
    final client = _client = RealtimeClient(
      uri: realtime.socketUri(apiBase: browserApi.baseUrl),
      authorize: notificationsApi.authorizeChannel,
    )..subscribe('users.$userId');
    var first = true;
    client.connection.listen((connected) {
      if (!connected) return;
      if (!first) {
        refreshBadges();
        onResync?.call();
      }
      first = false;
    });
    client.events.listen((event) {
      switch (event.event) {
        case 'message.created':
          onMessage?.call(ChatMessage.fromJson(event.data));
          refreshBadges();
        case 'notification.created':
          onNotification?.call(AppNotification.fromJson(event.data));
          refreshBadges();
        case 'conversation.read':
          refreshBadges();
      }
    });
    client.start();
  }

  /// Varios eventos seguidos piden los contadores una sola vez.
  void refreshBadges() {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 600), () async {
      try {
        showBadges(await notificationsApi.inbox());
      } on ApiException {
        // Se reintenta con el próximo evento.
      }
    });
  }

  void stop() {
    _poll?.cancel();
    unawaited(_client?.close());
  }
}

/// Hora corta: `9:30 a. m.` hoy, si no `lun 4 ene`.
String shortTime(DateTime utc) {
  final local = toLocal(utc);
  final now = toLocal(DateTime.now());
  if (local.year == now.year && local.month == now.month && local.day == now.day) return formatClock(utc);
  return formatLongDay(utc);
}

/// Un elemento con clase y, opcional, texto.
web.HTMLElement element(String tag, {String className = '', String? text}) {
  final e = web.document.createElement(tag) as web.HTMLElement;
  if (className.isNotEmpty) e.className = className;
  if (text != null) e.textContent = text;
  return e;
}

/// El avatar de una persona: la foto o sus iniciales.
web.HTMLElement avatar(String name, String url, {int size = 40}) {
  final root = element('span', className: 'user-avatar')..setAttribute('style', '--avatar-size: ${size}px');
  root.append(element('span', className: 'user-avatar__initials', text: initialsOf(name)));
  if (url.isNotEmpty) {
    final img = web.document.createElement('img') as web.HTMLImageElement
      ..className = 'user-avatar__image'
      ..alt = ''
      ..src = url;
    img.onError.listen((_) => img.remove());
    root.append(img);
  }
  return root;
}

String initialsOf(String name) {
  final words = name.trim().split(RegExp(r'\s+')).where((w) => w.isNotEmpty).take(2);
  return words.map((w) => w[0].toUpperCase()).join();
}

/// Un ícono del HTML de la página (`<template id="icon-...">`).
web.Node? iconFrom(String id) => (query('#icon-$id') as web.HTMLTemplateElement?)?.content.cloneNode(true);
