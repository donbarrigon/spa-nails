/// Cliente de la API del backend, compartido entre la app mobile y la web.
///
/// Dart puro: el transporte (`http.Client`) lo pone cada app.
library;

export 'src/agenda_admin_api.dart';
export 'src/api_client.dart';
export 'src/api_exception.dart';
export 'src/billing_api.dart';
export 'src/booking_api.dart';
export 'src/catalog_admin_api.dart';
export 'src/catalog_api.dart';
export 'src/chat_api.dart';
export 'src/errors/api_errors.dart';
export 'src/errors/auth_errors.dart';
export 'src/errors/profile_errors.dart';
export 'src/fetch.dart' show fetch, upload;
export 'src/profile_api.dart';
export 'src/realtime.dart';
export 'src/store_admin_api.dart';
export 'src/user_api.dart';
