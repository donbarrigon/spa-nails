import 'package:shared/shared.dart';
import 'package:test/test.dart';

SupplyContainer _container({int services = 5, int expected = 25, DateTime? finished}) => SupplyContainer(
  id: '1',
  variantId: '7',
  description: 'Acetona',
  openedAt: DateTime.utc(2026, 12, 1),
  finishedAt: finished,
  services: services,
  expectedServices: expected,
);

void main() {
  test('un envase dice cuánto lleva y cuánto duró', () {
    expect(_container().yieldLabel, '5 de 25 servicios');
    expect(_container(expected: 0).yieldLabel, '5 servicios');
    expect(_container(services: 1, expected: 0).yieldLabel, '1 servicio');
    expect(_container().duration(DateTime.utc(2026, 12, 1, 20)), 'menos de un día');
    expect(_container(finished: DateTime.utc(2026, 12, 13)).duration(DateTime.utc(2027)), '12 días');
  });

  test('el aviso de un pedido interno abre los insumos', () {
    expect(AppLink.parse('/supplies'), isA<SuppliesLink>());
  });

  test('un pedido sin costos se lee igual', () {
    final order = InternalOrder.fromJson(const {
      'id': '4',
      'requested_by': '2',
      'requester_name': 'Ana',
      'status': 'approved',
      'lines': [
        {'variant_id': '7', 'description': 'Acetona', 'requested': 12, 'quantity': 4, 'unit_cost': null},
      ],
      'created_at': '2026-12-20T10:00:00Z',
      'cost': null,
    });
    expect(order.status, InternalOrderStatus.approved);
    expect(order.cost, isNull);
    expect(order.pending, isTrue);
    expect(order.lines.single.quantity, 4);
  });
}
