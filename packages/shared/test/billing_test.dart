import 'package:shared/shared.dart';
import 'package:test/test.dart';

void main() {
  test('una venta en el local no tiene cita y dice de dónde salió', () {
    final sale = Account.fromJson(const {
      'id': '5',
      'appointment_id': null,
      'customer_name': 'Cliente de mostrador',
      'status': 'pending',
      'total': 11900,
      'tax': 1900,
      'due': 11900,
      'appointment_starts_at': null,
      'created_at': '2026-12-11T15:00:00Z',
      'lines': [
        {
          'id': '7',
          'kind': 'product',
          'description': 'Lima',
          'unit_price': 11900,
          'variant_id': '3',
          'tax_rate': 19,
          'tax_amount': 1900,
        },
      ],
    });

    expect(sale.isSale, isTrue);
    expect(sale.tax, 1900);
    expect(sale.lines.single.isProduct, isTrue);
    expect(sale.lines.single.taxRate, 19);
    expect(sale.origin((_) => 'hoy'), 'Compra en el local del hoy');
  });

  test('transferencia y tarjeta llevan la imagen del pago', () {
    expect(PaymentMethod.tryParse('transfer'), PaymentMethod.transfer);
    expect(PaymentMethod.tryParse('otro'), isNull);
    expect(
      [
        for (final m in PaymentMethod.values)
          if (m.needsReceipt) m,
      ],
      [PaymentMethod.transfer, PaymentMethod.card],
    );

    final payment = AccountPayment.fromJson(const {
      'id': '1',
      'method': 'card',
      'amount': 8000,
      'status': 'approved',
      'created_at': '2026-12-11T15:00:00Z',
      'receipt': {'path': 'payments/x.png'},
    });
    expect(payment.hasReceipt, isTrue);
  });

  test('una cuenta pagada dice qué falta sacar y una anulada qué falta revisar', () {
    Account read(String status, Map<String, Object?> line, {bool missing = false, int pending = 0}) =>
        Account.fromJson({
          'id': '5',
          'customer_name': 'Ana',
          'status': status,
          'total': 16000,
          'due': 0,
          'created_at': '2026-12-11T15:00:00Z',
          'missing_stock': missing,
          'pending_returns': pending,
          'lines': [
            {'id': '7', 'kind': 'product', 'description': 'Lima', 'unit_price': 8000, ...line},
          ],
        });

    final paid = read('paid', {'quantity': 2, 'stock_out': 1}, missing: true);
    expect(paid.missingStock, isTrue);
    expect(paid.lines.single.missing, 1);
    expect(paid.lines.single.returnStatus, isNull);

    final voided = read('void', {'quantity': 2, 'stock_out': 2, 'return_status': 'pending'}, pending: 1);
    expect(voided.pendingReturns, 1);
    expect(voided.lines.single.returnStatus, ReturnStatus.pending);
    expect(ReturnStatus.tryParse('kept')?.label, 'No volvió');
  });

  test('un código elige por separado servicios y productos', () {
    final old = DiscountCode.fromJson(const {
      'id': '1',
      'code': 'VIEJO',
      'kind': 'percent',
      'value': 10,
      'service_ids': ['3'],
    });
    expect(old.serviceScope, CodeScope.all);
    expect(old.productScope, CodeScope.none);

    const code = DiscountCode(
      code: 'LIMAS',
      kind: DiscountKind.percent,
      value: 50,
      serviceScope: CodeScope.none,
      serviceIds: ['3'],
      productScope: CodeScope.some,
      productIds: ['9'],
    );
    final json = code.toJson();
    expect(json['service_scope'], 'none');
    expect(json['service_ids'], isEmpty);
    expect(json['product_scope'], 'some');
    expect(json['product_ids'], ['9']);
  });
}
