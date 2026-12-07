import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:shared/shared.dart';

import 'core/bloc/bloc_provider.dart';
import 'core/bloc/bloc_widgets.dart';
import 'core/app_links.dart';
import 'core/config.dart';
import 'core/deps.dart';
import 'core/router.dart';
import 'core/theme/app_theme.dart';
import 'features/auth/session/session_bloc.dart';
import 'shell/app_shell.dart';
import 'shell/splash_page.dart';

class App extends StatefulWidget {
  const App({super.key});

  @override
  State<App> createState() => _AppState();
}

class _AppState extends State<App> {
  final _navigator = GlobalKey<NavigatorState>();
  late final AppLifecycleListener _lifecycle;
  StreamSubscription<String>? _taps;

  /// El enlace de un aviso que llegó antes de tener sesión.
  String? _pendingLink;

  SessionBloc get _session => BlocProvider.of<SessionBloc>(context);

  @override
  void initState() {
    super.initState();
    // Se revisa aquí y no en main: así el listener de abajo ya escucha cuando
    // llega el resultado.
    _session.add(const SessionChecked());
    // Al volver a la app se actualiza el usuario: pudo verificar el correo
    // desde el enlace del email en el navegador.
    _lifecycle = AppLifecycleListener(
      onResume: () {
        _session.add(const SessionRefreshRequested());
        unawaited(AppDeps.of(context).live.refreshInbox());
      },
    );
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      final push = AppDeps.of(context).push;
      _taps = push.taps.listen(_openLink);
      final initial = await push.initialLink();
      if (initial != null) _openLink(initial);
    });
  }

  /// Abre la pantalla de un aviso; sin sesión espera a que la haya.
  void _openLink(String link) {
    final navigator = _navigator.currentState;
    if (_session.state is! SessionActive || navigator == null) {
      _pendingLink = link;
      return;
    }
    unawaited(openAppLink(AppDeps.of(context), navigator, link));
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    unawaited(_taps?.cancel());
    super.dispose();
  }

  /// Al abrir sin sesión recordada se ofrece el login, con "Ahora no".
  void _onSession(BuildContext context, SessionState state) {
    final deps = AppDeps.of(context);
    switch (state) {
      case SessionActive(:final user):
        if (deps.live.userId != user.id) {
          unawaited(deps.live.start(user));
          unawaited(deps.push.register(deps.notificationsApi).catchError((Object e) => debugPrint('push: $e')));
        }
        if (_pendingLink case final link?) {
          _pendingLink = null;
          WidgetsBinding.instance.addPostFrameCallback((_) => _openLink(link));
        }
      case SessionGuest(:final promptLogin):
        unawaited(deps.live.stop());
        if (promptLogin) _navigator.currentState?.pushNamed(Routes.login);
      case SessionChecking():
        break;
    }
  }

  /// El tema elegido en las preferencias; sin sesión o sin elegir, el del dispositivo.
  static ThemeMode _themeMode(SessionState state) => switch (state) {
    SessionActive(:final user) => switch (user.theme) {
      ThemePreference.light => ThemeMode.light,
      ThemePreference.dark => ThemeMode.dark,
      null => ThemeMode.system,
    },
    _ => ThemeMode.system,
  };

  @override
  Widget build(BuildContext context) =>
      BlocBuilder<SessionState>(bloc: _session, builder: (context, state) => _app(_themeMode(state)));

  Widget _app(ThemeMode themeMode) => MaterialApp(
    title: AppConfig.appName,
    debugShowCheckedModeBanner: false,
    theme: AppTheme.light,
    darkTheme: AppTheme.dark,
    themeMode: themeMode,
    locale: const Locale('es'),
    supportedLocales: const [Locale('es')],
    localizationsDelegates: GlobalMaterialLocalizations.delegates,
    navigatorKey: _navigator,
    onGenerateRoute: onGenerateRoute,
    builder: (context, child) => BlocListener<SessionState>(bloc: _session, listener: _onSession, child: child!),
    home: BlocBuilder<SessionState>(
      bloc: _session,
      builder: (context, state) => state is SessionChecking ? const SplashPage() : const AppShell(),
    ),
  );
}
