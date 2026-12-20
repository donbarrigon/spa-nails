import 'package:shared/shared.dart';
import 'package:test/test.dart';

const _red = ProductVariant(id: '1', name: 'Rojo', barcode: '036000291452');
const _polish = Product(
  name: 'Esmalte',
  brand: 'Masglo',
  category: 'Esmaltes',
  variants: [
    _red,
    ProductVariant(id: '2', name: 'Azul'),
  ],
);

PurchaseLine _line(int cost, {int last = 0, int quantity = 10}) =>
    PurchaseLine(id: '1', variantId: '1', description: 'Esmalte', quantity: quantity, unitCost: cost, lastCost: last);

void main() {
  test('encuentra la variante por el código, también con el cero de EAN-13', () {
    final items = StockItem.of([_polish]);
    expect(StockItem.byBarcode(items, '036000291452')?.name, 'Masglo Esmalte · Rojo');
    expect(StockItem.byBarcode(items, '0036000291452')?.variant.id, '1');
    expect(StockItem.byBarcode(items, '999'), isNull);
    expect(StockItem.byBarcode(items, ' '), isNull);
    expect(
      [
        for (final i in items)
          if (i.matches('masglo azul')) i.variant.id,
      ],
      ['2'],
    );
  });

  test('avisa si la suma no da la factura o un costo cambió mucho', () {
    expect(_line(5900, last: 5000).costJumped, isFalse);
    expect(_line(50000, last: 5000).costJumped, isTrue);
    expect(_line(50000).costJumped, isFalse);

    final purchase = Purchase(
      supplierId: '1',
      invoiceNumber: 'A1',
      invoiceTotal: 50000,
      total: 500000,
      lines: [_line(50000, last: 5000)],
    );
    expect(purchase.warnings(formatMoney), [
      r'Los productos suman $500.000 y la factura dice $50.000.',
      r'Esmalte: antes costó $5.000 y ahora $50.000.',
    ]);
  });

  test('está por acabarse con el mínimo o menos', () {
    expect(const ProductVariant(stockStore: 2, minStore: 2).low, isTrue);
    expect(const ProductVariant(stockStore: 3, minStore: 2).low, isFalse);
    expect(const ProductVariant().low, isFalse);
  });
}
