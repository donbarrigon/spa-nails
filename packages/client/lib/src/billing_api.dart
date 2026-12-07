import 'dart:typed_data';

import 'package:shared/shared.dart';

import 'api_client.dart';

/// "Mis cuentas", el saldo a favor, el pago en línea y las promociones del
/// cliente.
class BillingApi {
  BillingApi(this._api);

  final ApiClient _api;

  /// Las cuentas del usuario: las por pagar primero.
  Future<List<Account>> accounts() async => [
    for (final json in (await _api.get('/api/accounts')).body! as List<Object?>)
      Account.fromJson(json! as Map<String, Object?>),
  ];

  Future<Account> account(String id) async => Account.fromJson((await _api.get('/api/accounts/$id')).json);

  /// Genera (si falta) la cuenta de una cita para pagarla por adelantado.
  Future<Account> prepay(String appointmentId) async =>
      Account.fromJson((await _api.post('/api/appointments/$appointmentId/account', const {})).json);

  /// Usa un código de descuento. `422` en `code` si no sirve (o si la
  /// promoción de la cita ya descuenta más).
  Future<Account> applyCode(String id, String code) async =>
      Account.fromJson((await _api.post('/api/accounts/$id/discount-code', {'code': code.trim()})).json);

  Future<Account> removeCode(String id) async =>
      Account.fromJson((await _api.delete('/api/accounts/$id/discount-code')).json);

  /// Paga con el saldo a favor; [amount] 0 = todo lo que alcance.
  Future<Account> payWithBalance(String id, {int amount = 0}) async =>
      Account.fromJson((await _api.post('/api/accounts/$id/balance-payment', {'amount': amount})).json);

  /// El enlace al pago en línea (Wompi) por lo que falta. `409` si el pago
  /// en línea no está configurado.
  Future<String> checkoutUrl(String id) async =>
      (await _api.post('/api/accounts/$id/checkout', const {})).json['url']! as String;

  Future<Balance> balance() async => Balance.fromJson((await _api.get('/api/balance')).json);

  /// Las promociones vigentes; con [unseen], solo las que el usuario no vio.
  Future<List<Promotion>> promotions({bool unseen = false}) async => [
    for (final json in (await _api.get('/api/promotions${unseen ? '?unseen=1' : ''}')).body! as List<Object?>)
      Promotion.fromJson(json! as Map<String, Object?>),
  ];

  /// Marca que el usuario ya vio la promoción en el aviso al entrar.
  Future<void> markPromotionSeen(String id) async => _api.post('/api/promotions/$id/view', const {});
}

/// Cuentas, promociones y códigos en el dashboard (`/api/admin/...`).
class BillingAdminApi {
  BillingAdminApi(this._api);

  final ApiClient _api;

  /// Hasta 100 cuentas; [status] pending, paid o void.
  Future<List<Account>> accounts({AccountStatus? status, String q = '', String? userId}) async {
    final query = <String, String>{
      if (status != null) 'status': status.value,
      if (q.trim().isNotEmpty) 'q': q.trim(),
      'user_id': ?userId,
    };
    final path = Uri(path: '/api/admin/accounts', queryParameters: query.isEmpty ? null : query).toString();
    return [
      for (final json in (await _api.get(path)).body! as List<Object?>) Account.fromJson(json! as Map<String, Object?>),
    ];
  }

  Future<Account> account(String id) async => Account.fromJson((await _api.get('/api/admin/accounts/$id')).json);

  /// La cuenta de una cita (la genera si falta).
  Future<Account> accountOf(String appointmentId) async =>
      Account.fromJson((await _api.post('/api/admin/appointments/$appointmentId/account', const {})).json);

  Future<Account> setShowNames(String id, bool showNames) async =>
      Account.fromJson((await _api.put('/api/admin/accounts/$id', {'show_names': showNames})).json);

  /// Un cargo ([discount] false) o descuento con precio libre y motivo.
  Future<Account> addLine(
    String id, {
    required bool discount,
    required String description,
    required int amount,
    required String reason,
  }) async => Account.fromJson(
    (await _api.post('/api/admin/accounts/$id/lines', {
      'kind': discount ? 'discount' : 'charge',
      'description': description.trim(),
      'amount': amount,
      'reason': reason.trim(),
    })).json,
  );

  Future<Account> removeLine(String lineId) async =>
      Account.fromJson((await _api.delete('/api/admin/account-lines/$lineId')).json);

  /// Un pago en efectivo o con el saldo del cliente; [amount] 0 = lo que falta.
  Future<Account> pay(String id, PaymentMethod method, {int amount = 0}) async => Account.fromJson(
    (await _api.post('/api/admin/accounts/$id/payments', {'method': method.value, 'amount': amount})).json,
  );

  Future<Account> voidAccount(String id, String reason) async =>
      Account.fromJson((await _api.post('/api/admin/accounts/$id/void', {'reason': reason.trim()})).json);

  Future<Account> applyCode(String id, String code) async =>
      Account.fromJson((await _api.post('/api/admin/accounts/$id/discount-code', {'code': code.trim()})).json);

  Future<Account> removeCode(String id) async =>
      Account.fromJson((await _api.delete('/api/admin/accounts/$id/discount-code')).json);

  Future<Balance> balanceOf(String userId) async =>
      Balance.fromJson((await _api.get('/api/admin/customers/$userId/balance')).json);

  /// Registra una devolución del saldo a favor hecha fuera de la app.
  Future<Balance> refund(String userId, int amount, String note) async => Balance.fromJson(
    (await _api.post('/api/admin/customers/$userId/refunds', {'amount': amount, 'note': note.trim()})).json,
  );

  Future<List<Promotion>> promotions() async => [
    for (final json in (await _api.get('/api/admin/promotions')).body! as List<Object?>)
      Promotion.fromJson(json! as Map<String, Object?>),
  ];

  /// Crea ([id] null) o edita una promoción.
  Future<Promotion> savePromotion(Promotion promotion, {String? id}) async => Promotion.fromJson(
    (id == null
            ? await _api.post('/api/admin/promotions', promotion.toJson())
            : await _api.put('/api/admin/promotions/$id', promotion.toJson()))
        .json,
  );

  Future<Promotion> publishPromotion(String id, {required bool publish}) async => Promotion.fromJson(
    (publish
            ? await _api.post('/api/admin/promotions/$id/publication', const {})
            : await _api.delete('/api/admin/promotions/$id/publication'))
        .json,
  );

  Future<void> deletePromotion(String id) async => _api.delete('/api/admin/promotions/$id');

  /// Sube la imagen de la promoción (JPG, PNG o WebP de hasta 5 MB).
  Future<Promotion> uploadPromotionImage(String id, Uint8List bytes, String filename) async => Promotion.fromJson(
    (await _api.upload('/api/admin/promotions/$id/image', field: 'image', bytes: bytes, filename: filename)).json,
  );

  Future<Promotion> deletePromotionImage(String id) async =>
      Promotion.fromJson((await _api.delete('/api/admin/promotions/$id/image')).json);

  Future<List<DiscountCode>> codes() async => [
    for (final json in (await _api.get('/api/admin/discount-codes')).body! as List<Object?>)
      DiscountCode.fromJson(json! as Map<String, Object?>),
  ];

  Future<DiscountCode> saveCode(DiscountCode code, {String? id}) async => DiscountCode.fromJson(
    (id == null
            ? await _api.post('/api/admin/discount-codes', code.toJson())
            : await _api.put('/api/admin/discount-codes/$id', code.toJson()))
        .json,
  );

  Future<void> deleteCode(String id) async => _api.delete('/api/admin/discount-codes/$id');
}
