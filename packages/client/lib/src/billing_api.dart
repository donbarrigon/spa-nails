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

  /// La imagen de un pago por transferencia o tarjeta de una cuenta propia.
  Future<Uint8List> receipt(String accountId, String paymentId) =>
      _api.download('/api/accounts/$accountId/payments/$paymentId/receipt');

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

  /// Hasta 100 cuentas; [status] pending, paid o void; con [sales], solo las
  /// ventas en el local.
  Future<List<Account>> accounts({AccountStatus? status, String q = '', String? userId, bool sales = false}) async {
    final query = <String, String>{
      if (status != null) 'status': status.value,
      if (q.trim().isNotEmpty) 'q': q.trim(),
      'user_id': ?userId,
      if (sales) 'sales': '1',
    };
    final path = Uri(path: '/api/admin/accounts', queryParameters: query.isEmpty ? null : query).toString();
    return [
      for (final json in (await _api.get(path)).body! as List<Object?>) Account.fromJson(json! as Map<String, Object?>),
    ];
  }

  Future<Account> account(String id) async => Account.fromJson((await _api.get('/api/admin/accounts/$id')).json);

  /// Abre una venta en el local, a nombre de un cliente registrado
  /// ([userId]) o de [customerName] (vacío = cliente de mostrador).
  Future<Account> openSale({String? userId, String customerName = ''}) async => Account.fromJson(
    (await _api.post('/api/admin/accounts', {'user_id': userId, 'customer_name': customerName.trim()})).json,
  );

  /// Los productos que se venden en el local, sin costos.
  Future<List<Product>> saleProducts() async => [
    for (final json in (await _api.get('/api/admin/sale-products')).body! as List<Object?>)
      Product.fromJson(json! as Map<String, Object?>),
  ];

  /// Vende [quantity] de la variante en la cuenta: sale de la tienda. `409` si
  /// no alcanza.
  Future<Account> addProduct(String id, String variantId, {int quantity = 1}) async => Account.fromJson(
    (await _api.post('/api/admin/accounts/$id/products', {'variant_id': variantId, 'quantity': quantity})).json,
  );

  /// Cambia cuánto se vende de un producto; lo que se quita vuelve a la tienda.
  Future<Account> setLineQuantity(String lineId, int quantity) async =>
      Account.fromJson((await _api.put('/api/admin/account-lines/$lineId', {'quantity': quantity})).json);

  /// La imagen de un pago por transferencia o tarjeta.
  Future<Uint8List> receipt(String accountId, String paymentId) =>
      _api.download('/api/admin/accounts/$accountId/payments/$paymentId/receipt');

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

  /// Un pago en efectivo, transferencia, tarjeta o con el saldo del cliente;
  /// [amount] 0 = lo que falta. Transferencia y tarjeta van con [receipt], la
  /// imagen del pago (JPG, PNG o WebP de hasta 10 MB).
  Future<Account> pay(
    String id,
    PaymentMethod method, {
    int amount = 0,
    Uint8List? receipt,
    String receiptName = 'pago.jpg',
  }) async {
    final path = '/api/admin/accounts/$id/payments';
    if (receipt == null) {
      return Account.fromJson((await _api.post(path, {'method': method.value, 'amount': amount})).json);
    }
    final response = await _api.upload(
      path,
      method: 'POST',
      field: 'receipt',
      bytes: receipt,
      filename: receiptName,
      fields: {'method': method.value, 'amount': '$amount'},
    );
    return Account.fromJson(response.json);
  }

  Future<Account> voidAccount(String id, String reason) async =>
      Account.fromJson((await _api.post('/api/admin/accounts/$id/void', {'reason': reason.trim()})).json);

  /// El encargado dice si el producto de una cuenta anulada volvió a la
  /// tienda (entra de nuevo) o no.
  Future<Account> reviewReturn(String lineId, {required bool returned}) async =>
      Account.fromJson((await _api.put('/api/admin/account-lines/$lineId/return', {'returned': returned})).json);

  /// Saca de la tienda lo que faltó al pagar en línea, cuando ya llegó.
  Future<Account> takeMissingStock(String id) async =>
      Account.fromJson((await _api.post('/api/admin/accounts/$id/stock', const {})).json);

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
