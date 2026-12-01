import 'package:client/client.dart';
import 'package:test/test.dart';

void main() {
  test('traduce los mensajes de campo del catálogo', () {
    expect(CatalogErrors.field('the name field is required'), 'Es obligatorio.');
    expect(CatalogErrors.field('the name field must be at least 3'), 'Debe tener al menos 3.');
    expect(CatalogErrors.field('the price field must be between 0 and 10000000'), 'Debe estar entre 0 y 10000000.');
    expect(
      CatalogErrors.field('the sections.0.title field is required and must be at most 60 characters'),
      'Es obligatorio y puede tener hasta 60 caracteres.',
    );
    expect(CatalogErrors.field('the sections.1.steps field must have between 1 and 20 items'), 'Agrega entre 1 y 20 líneas.');
    expect(CatalogErrors.field('algo desconocido'), 'algo desconocido');
  });

  test('mensaje general según el estado', () {
    expect(CatalogErrors.of(const ApiException(403, 'missing permission')), 'No tienes permiso para hacer esto.');
    expect(
      CatalogErrors.of(const ApiException(422, 'Some extras do not exist')),
      'Algún extra marcado ya no existe. Recarga la página.',
    );
  });

  test('fields conserva la ruta del campo', () {
    const e = ApiException(422, 'invalid', fields: {'extras.0.price': 'the extras.0.price field must be a valid price'});
    expect(CatalogErrors.fields(e), {'extras.0.price': 'El precio no es válido.'});
  });
}
