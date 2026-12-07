import 'dart:io';

import 'package:client/client.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import 'app.dart';
import 'core/api.dart';
import 'core/bloc/bloc_provider.dart';
import 'core/config.dart';
import 'core/deps.dart';
import 'core/google_auth.dart';
import 'core/push.dart';
import 'core/session_storage.dart';
import 'features/auth/session/session_bloc.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  AppConfig.ensureLoaded();
  if (AppConfig.allowBadCertificates) HttpOverrides.global = DevHttpOverrides();
  _registerFontLicenses();

  final api = createApiClient();
  final userApi = UserApi(api);
  final google = GoogleAuth();
  final storage = SessionStorage();
  final notificationsApi = NotificationsApi(api);
  final push = PushNotifications();
  try {
    await push.init();
  } on Object catch (e) {
    // Sin push la app sigue: los avisos llegan en vivo con la app abierta.
    debugPrint('push init: $e');
  }

  runApp(
    AppDeps(
      api: api,
      userApi: userApi,
      profileApi: ProfileApi(api),
      catalogApi: CatalogApi(api),
      catalogAdminApi: CatalogAdminApi(api),
      trashApi: TrashApi(api),
      bookingApi: BookingApi(api),
      agendaAdminApi: AgendaAdminApi(api),
      google: google,
      sessionStorage: storage,
      notificationsApi: notificationsApi,
      push: push,
      child: BlocProvider<SessionBloc>(
        create: () => SessionBloc(
          api: api,
          userApi: userApi,
          storage: storage,
          google: google,
          beforeLogout: () => push.unregister(notificationsApi),
        ),
        child: const App(),
      ),
    ),
  );
}

/// Las fuentes son OFL: su licencia aparece en la pantalla de licencias.
void _registerFontLicenses() {
  LicenseRegistry.addLicense(() async* {
    for (final (font, file) in [('DM Sans', 'OFL-DMSans.txt'), ('Playfair Display', 'OFL-PlayfairDisplay.txt')]) {
      yield LicenseEntryWithLineBreaks([font], await rootBundle.loadString('assets/fonts/$file'));
    }
  });
}
