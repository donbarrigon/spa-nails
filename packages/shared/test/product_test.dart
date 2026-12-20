import 'package:shared/shared.dart';
import 'package:test/test.dart';

const _polish = Product(
  name: 'Esmalte semipermanente',
  brand: 'Masglo',
  category: 'Esmaltes',
  variants: [ProductVariant(name: 'Carmín', barcode: '770100')],
);

void main() {
  test('busca por palabras en cualquier campo, sin tildes ni mayúsculas', () {
    expect(_polish.matches('masglo CARMIN'), isTrue);
    expect(_polish.matches('770100'), isTrue);
    expect(_polish.matches(''), isTrue);
    expect(_polish.matches('masglo azul'), isFalse);
  });

  test('avisa de los nombres casi iguales', () {
    expect(similarProducts('esmalte semi permanente', [_polish]), [_polish]);
    expect(similarProducts('Esmalte semipermanent', [_polish]), [_polish]);
    expect(similarProducts('Removedor', [_polish]), isEmpty);
    expect(similarProducts('', [_polish]), isEmpty);
  });
}
