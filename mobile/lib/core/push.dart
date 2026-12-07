import 'dart:async';
import 'dart:io';

import 'package:client/client.dart';
import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';

import 'config.dart';

/// Avisos del sistema operativo: push de Firebase en Android e iOS (también
/// con la app cerrada) y avisos locales en escritorio y con la app abierta.
///
/// Tocar un aviso emite su enlace en [taps] (ej. `/messages/3`); el que
/// abrió la app está en [initialLink].
class PushNotifications {
  final _local = FlutterLocalNotificationsPlugin();
  final _taps = StreamController<String>.broadcast();
  StreamSubscription<String>? _tokenRefresh;
  String? _token;
  var _ready = false;

  /// La conversación en pantalla: sus mensajes no se avisan.
  String? activeConversation;

  Stream<String> get taps => _taps.stream;

  /// Firebase solo existe en Android e iOS, y solo si `env.json` lo trae.
  static bool get hasFirebase =>
      !kIsWeb &&
      (Platform.isAndroid || Platform.isIOS) &&
      AppConfig.firebaseApiKey.isNotEmpty &&
      AppConfig.firebaseProjectId.isNotEmpty;

  /// Sin Firebase, quien avisa es la app con los eventos en vivo.
  bool get showsLiveEvents => !hasFirebase;

  static const _channel = AndroidNotificationChannel(
    'avisos',
    'Avisos',
    description: 'Mensajes y avisos de tus citas',
    importance: Importance.high,
  );

  Future<void> init() async {
    if (_ready || kIsWeb) return;
    _ready = true;
    try {
      await _local.initialize(
        settings: const InitializationSettings(
          android: AndroidInitializationSettings('@mipmap/ic_launcher'),
          iOS: DarwinInitializationSettings(
            requestAlertPermission: false,
            requestBadgePermission: false,
            requestSoundPermission: false,
          ),
          macOS: DarwinInitializationSettings(),
          linux: LinuxInitializationSettings(defaultActionName: 'Abrir'),
          windows: WindowsInitializationSettings(
            appName: AppConfig.appName,
            appUserModelId: 'MRNails.App',
            guid: 'a7d3f2b4-6c1e-4f5a-9b8d-2e4c6a8f1b3d',
          ),
        ),
        onDidReceiveNotificationResponse: (response) => _tapped(response.payload),
      );
      await _local
          .resolvePlatformSpecificImplementation<AndroidFlutterLocalNotificationsPlugin>()
          ?.createNotificationChannel(_channel);
    } on Object catch (e) {
      debugPrint('push: local notifications unavailable: $e');
    }
    if (!hasFirebase) return;

    await Firebase.initializeApp(
      options: FirebaseOptions(
        apiKey: AppConfig.firebaseApiKey,
        appId: Platform.isIOS ? AppConfig.firebaseIosAppId : AppConfig.firebaseAndroidAppId,
        messagingSenderId: AppConfig.firebaseSenderId,
        projectId: AppConfig.firebaseProjectId,
        iosBundleId: AppConfig.firebaseIosBundleId.isEmpty ? null : AppConfig.firebaseIosBundleId,
      ),
    );
    // Con la app abierta FCM no muestra nada: se muestra como aviso local,
    // menos los mensajes de la conversación que está en pantalla.
    FirebaseMessaging.onMessage.listen((message) {
      final link = message.data['link'] as String? ?? '';
      if (activeConversation != null && link == '/messages/$activeConversation') return;
      show(
        title: message.notification?.title ?? message.data['title'] as String? ?? '',
        body: message.notification?.body ?? message.data['body'] as String? ?? '',
        link: link,
      );
    });
    FirebaseMessaging.onMessageOpenedApp.listen((message) => _tapped(message.data['link'] as String?));
  }

  /// El enlace del aviso que abrió la app, si fue así.
  Future<String?> initialLink() async {
    if (hasFirebase) {
      final message = await FirebaseMessaging.instance.getInitialMessage();
      if (message?.data['link'] case final String link when link.isNotEmpty) return link;
    }
    try {
      final launch = await _local.getNotificationAppLaunchDetails();
      if (launch?.didNotificationLaunchApp ?? false) return launch!.notificationResponse?.payload;
    } on Object {
      // Plataforma sin avisos locales.
    }
    return null;
  }

  /// Pide permiso y registra el token de este celular para la sesión.
  Future<void> register(NotificationsApi api) async {
    if (!hasFirebase) {
      await _requestLocalPermission();
      return;
    }
    final messaging = FirebaseMessaging.instance;
    final settings = await messaging.requestPermission();
    if (settings.authorizationStatus == AuthorizationStatus.denied) return;
    // El token de registro clásico es el que manda el backend en
    // `message.token` de la API HTTP v1. register()/onRegistered dan un ID de
    // instalación (FID) para otro tipo de envío que el backend no usa.
    // ignore: deprecated_member_use
    final token = _token = await messaging.getToken();
    if (token == null) return;
    await api.subscribe(kind: 'fcm', endpoint: token, platform: Platform.operatingSystem);
    await _tokenRefresh?.cancel();
    // ignore: deprecated_member_use
    _tokenRefresh = messaging.onTokenRefresh.listen((token) {
      _token = token;
      unawaited(api.subscribe(kind: 'fcm', endpoint: token, platform: Platform.operatingSystem));
    });
  }

  /// Al cerrar sesión: este celular deja de recibir los avisos de la cuenta.
  Future<void> unregister(NotificationsApi api) async {
    await _tokenRefresh?.cancel();
    _tokenRefresh = null;
    final token = _token;
    _token = null;
    if (token == null) return;
    try {
      await api.unsubscribe(token);
    } on ApiException {
      // La sesión ya se cerró: el backend borra el token cuando FCM lo rechace.
    }
  }

  var _nextId = 0;

  /// Muestra un aviso del sistema que abre [link] al tocarlo.
  Future<void> show({required String title, required String body, required String link}) async {
    if (!_ready) return;
    try {
      await _local.show(
        id: _nextId++,
        title: title,
        body: body,
        payload: link,
        notificationDetails: NotificationDetails(
          android: AndroidNotificationDetails(
            _channel.id,
            _channel.name,
            channelDescription: _channel.description,
            importance: Importance.high,
            priority: Priority.high,
          ),
          iOS: const DarwinNotificationDetails(),
          macOS: const DarwinNotificationDetails(),
          linux: const LinuxNotificationDetails(),
        ),
      );
    } on Object catch (e) {
      debugPrint('push: could not show a notification: $e');
    }
  }

  Future<void> _requestLocalPermission() async {
    try {
      await _local
          .resolvePlatformSpecificImplementation<AndroidFlutterLocalNotificationsPlugin>()
          ?.requestNotificationsPermission();
      await _local.resolvePlatformSpecificImplementation<MacOSFlutterLocalNotificationsPlugin>()?.requestPermissions(
        alert: true,
        sound: true,
      );
    } on Object {
      // Plataforma sin permiso que pedir.
    }
  }

  void _tapped(String? link) {
    if (link != null && link.isNotEmpty && !_taps.isClosed) _taps.add(link);
  }
}
