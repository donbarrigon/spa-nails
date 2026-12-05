import 'dart:convert';

import 'package:client/client.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:shared/shared.dart';
import 'package:spa_nails_mobile/features/dashboard/catalog/catalog_bloc.dart';
import 'package:spa_nails_mobile/features/dashboard/catalog/section_draft.dart';

Map<String, Object?> _service(String id, String name) => {
  'id': id,
  'draft': {
    'name': name,
    'short_description': 'Corta',
    'price': 45000,
    'duration_min': 60,
    'category': 'Manos',
    'card': {'image': null, 'background': 'mint', 'badge': 'new', 'featured': false},
    'extras': [
      {'extra_id': '7', 'price': 6000, 'duration_min': 15, 'active': true},
    ],
    'sections': [
      {
        'type': 'process',
        'title': 'Así lo hacemos',
        'steps': ['Limado'],
      },
      {
        'type': 'faq',
        'items': [
          {'question': '¿Duele?', 'answer': 'No.'},
        ],
      },
      {'type': 'text', 'title': null, 'body': 'Hola'},
    ],
    'active': true,
  },
  'published': null,
  'published_at': null,
  'position': 0,
  'has_unpublished_changes': true,
};

/// Bloc contra un backend falso: [order] responde el `PUT` del orden.
(CatalogBloc, List<Object?>) _bloc(http.Response Function() order) {
  final sent = <Object?>[];
  final api = ApiClient(
    baseUrl: Uri.parse('https://api.test'),
    httpClient: MockClient((r) async {
      return switch (r.url.path) {
        '/api/csrf-cookie' => http.Response('', 204),
        '/api/admin/catalog/services' => http.Response(
          jsonEncode([_service('1', 'Uno'), _service('2', 'Dos'), _service('3', 'Tres')]),
          200,
        ),
        '/api/admin/catalog/service-order' => () {
          sent.add(jsonDecode(r.body));
          return order();
        }(),
        _ => http.Response('', 404),
      };
    }),
  );
  return (CatalogBloc(CatalogAdminApi(api)), sent);
}

Future<CatalogState> _settle(CatalogBloc bloc) async {
  await Future<void>.delayed(const Duration(milliseconds: 20));
  return bloc.state;
}

List<String> _names(CatalogState state) => [for (final s in (state as CatalogLoaded).services) s.draft.name];

void main() {
  test('el servicio lee el borrador con sus secciones', () {
    final service = Service.fromJson(_service('1', 'Uno'));

    expect(service.draft.card.background, CardBackground.mint);
    expect(service.draft.card.badge, CardBadge.isNew);
    expect(service.draft.extras.single.extraId, '7');
    expect(service.draft.sections.map((s) => s.type), [SectionType.process, SectionType.faq, SectionType.text]);
    expect(service.draft.sections[1].faq.single.answer, 'No.');
    expect(service.draft.toJson()['sections'], [
      {
        'type': 'process',
        'title': 'Así lo hacemos',
        'steps': ['Limado'],
      },
      {
        'type': 'faq',
        'items': [
          {'question': '¿Duele?', 'answer': 'No.'},
        ],
      },
      {'type': 'text', 'title': null, 'body': 'Hola'},
    ]);
  });

  test('reordenar guarda todos los ids en el orden nuevo', () async {
    final (bloc, sent) = _bloc(() => http.Response('', 204));
    await _settle(bloc);

    bloc.add(const CatalogReordered(2, 0));
    final state = await _settle(bloc);

    expect(_names(state), ['Tres', 'Uno', 'Dos']);
    expect(sent, [
      {
        'ids': ['3', '1', '2'],
      },
    ]);
  });

  test('si el backend rechaza el orden vuelve al de antes', () async {
    final (bloc, _) = _bloc(() => http.Response(jsonEncode({'message': 'No tienes permiso.'}), 403));
    await _settle(bloc);

    bloc.add(const CatalogReordered(0, 2));
    final state = await _settle(bloc);

    expect(_names(state), ['Uno', 'Dos', 'Tres']);
    expect((state as CatalogLoaded).error, 'No tienes permiso.');
  });

  test('las preguntas frecuentes se escriben separadas por una línea en blanco', () {
    final draft = SectionDraft(const Section(type: SectionType.faq))
      ..faq.text = '¿Duele?\nNo.\n\n¿Cuánto dura?\nTres semanas\ncon cuidados.';

    final faq = draft.toSection().faq;
    expect([for (final item in faq) item.question], ['¿Duele?', '¿Cuánto dura?']);
    expect(faq.last.answer, 'Tres semanas\ncon cuidados.');
  });
}
