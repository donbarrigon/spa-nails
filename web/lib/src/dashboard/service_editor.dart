import 'dart:js_interop';

import 'package:client/client.dart';
import 'package:shared/shared.dart' show readId;
import 'package:web/web.dart' as web;

import '../components/app_button.dart';
import '../components/snack_bar.dart';
import '../core/form_view.dart';
import '../core/page.dart';

/// Editor de un servicio del dashboard. Guarda el borrador, publica y quita
/// del catálogo, y deja agregar, quitar y ordenar las secciones.
void initServiceEditor() {
  final element = query('#service-form');
  if (element == null) return;
  final editor = _ServiceEditor(element);
  editor.init();
}

final class _ServiceEditor {
  _ServiceEditor(this.element)
      : form = FormView(element, errorId: 'service-error'),
        sections = query('#sections', element)!;

  final web.Element element;
  final FormView form;
  final web.Element sections;

  String get id => element.getAttribute('data-id') ?? '';

  void init() {
    form.onSubmit.listen((_) async {
      if (await save()) showSnackBar('Borrador guardado');
    });

    sections.onClick.listen((event) {
      final button = (event.target as web.Element?)?.closest('[data-section-action]');
      if (button == null) return;
      final section = button.closest('[data-section]')!;
      switch (button.getAttribute('data-section-action')) {
        case 'up':
          if (section.previousElementSibling case final previous?) sections.insertBefore(section, previous);
        case 'down':
          if (section.nextElementSibling case final next?) sections.insertBefore(next, section);
        case 'remove':
          section.remove();
      }
    });

    query('#add-section', element)?.onClick.listen((_) {
      final kind = (query('#section-kind', element)! as web.HTMLSelectElement).value;
      final template = query('#section-blank-$kind', element)! as web.HTMLTemplateElement;
      final section = (template.content.cloneNode(true) as web.DocumentFragment).firstElementChild!;
      sections.appendChild(section);
      (query('input, textarea', section) as web.HTMLElement?)?.focus();
    });

    for (final button in queryAll('[data-action]', element)) {
      button.onClick.listen((_) => _action(button));
    }
  }

  Future<void> _action(web.Element button) async {
    switch (button.getAttribute('data-action')) {
      case 'publish':
        // Publica lo que está en pantalla: primero guarda el borrador.
        if (!await save()) return;
        if (await _post(button, '/publish')) {
          showSnackBar('Publicado. Los clientes ya lo ven.');
          _reloadSoon();
        }
      case 'unpublish':
        if (!web.window.confirm('¿Quitar el servicio del catálogo? El borrador se conserva.')) return;
        if (await _post(button, '/unpublish')) {
          showSnackBar('Quitado del catálogo');
          _reloadSoon();
        }
      case 'delete':
        if (!web.window.confirm('¿Eliminar este servicio? Deja de verse en el catálogo.')) return;
        final loading = AppButton(button)..loading = true;
        try {
          await api('/api/admin/catalog/services/$id', method: 'DELETE');
          go('/dashboard/catalog');
        } on ApiException catch (e) {
          form.show(message: CatalogErrors.of(e));
        } finally {
          loading.loading = false;
        }
    }
  }

  Future<bool> _post(web.Element button, String path) async {
    final loading = AppButton(button)..loading = true;
    try {
      await api('/api/admin/catalog/services/$id$path');
      return true;
    } on ApiException catch (e) {
      form.show(message: CatalogErrors.of(e));
      return false;
    } finally {
      loading.loading = false;
    }
  }

  /// Recarga para ver el estado nuevo, dejando leer el aviso.
  void _reloadSoon() => Future.delayed(const Duration(milliseconds: 900), () => web.window.location.reload());

  /// Guarda el borrador. Al crear, lleva a la página del servicio nuevo.
  Future<bool> save() async {
    _clearErrors();
    form.busy = true;
    final (body, extraRows) = _body();
    try {
      if (id.isEmpty) {
        final res = await api('/api/admin/catalog/services', body: body);
        go('/dashboard/catalog/services/${readId(res.json['_id'])}');
      } else {
        await api('/api/admin/catalog/services/$id', method: 'PUT', body: body);
      }
      return true;
    } on ApiException catch (e) {
      _showErrors(e, extraRows);
      return false;
    } finally {
      form.busy = false;
    }
  }

  // === Body ==================================================

  /// El body de la API y las filas de los extras enviados, en orden (los
  /// errores `extras.<i>` se refieren a esa lista).
  (Map<String, Object?>, List<web.Element>) _body() {
    final extraRows = [
      for (final row in queryAll('[data-extra-id]', element))
        if (_checked(row, '[data-extra="included"]')) row,
    ];
    final body = <String, Object?>{
      'name': form.value('name'),
      'short_description': form.value('short_description'),
      'price': int.tryParse(form.value('price').trim()) ?? -1,
      'duration_min': int.tryParse(form.value('duration_min').trim()) ?? 0,
      'category': form.value('category'),
      'background': (query('input[name="background"]:checked', element) as web.HTMLInputElement?)?.value ?? 'rose',
      'badge': switch ((query('select[name="badge"]', element)! as web.HTMLSelectElement).value) {
        '' => null,
        final badge => badge,
      },
      'featured': form.checked('featured'),
      'active': form.checked('active'),
      'extras': [
        for (final row in extraRows)
          {
            'extra_id': row.getAttribute('data-extra-id'),
            'price': int.tryParse(_input(row, '[data-extra="price"]')) ?? -1,
            'duration_min': int.tryParse(_input(row, '[data-extra="duration_min"]')) ?? 0,
            'active': _checked(row, '[data-extra="active"]'),
          },
      ],
      'sections': [for (final section in queryAll(':scope > [data-section]', sections)) _section(section)],
    };
    return (body, extraRows);
  }

  Map<String, Object?> _section(web.Element s) {
    String text(String name) => _input(s, '[data-input="$name"]');
    int? days(String name) => int.tryParse(text(name));
    return switch (s.getAttribute('data-section')) {
      'process' => {'type': 'process', 'title': text('title'), 'steps': _lines(text('steps'))},
      'extras' => {'type': 'extras', 'title': text('title')},
      'recommended' => {
          'type': 'recommended',
          'title': text('title'),
          'service_ids': [
            for (final box in queryAll('[data-input="service_ids"]', s))
              if ((box as web.HTMLInputElement).checked) box.value,
          ],
        },
      'includes' => {'type': 'includes', 'included': _lines(text('included')), 'excluded': _lines(text('excluded'))},
      'aftercare' => {
          'type': 'aftercare',
          'text': text('text'),
          'lasts_days': days('lasts_days'),
          'touch_up_days': days('touch_up_days'),
        },
      'warnings' => {'type': 'warnings', 'items': _lines(text('items'))},
      'faq' => {'type': 'faq', 'items': _faq(text('faq'))},
      _ => {'type': 'text', 'title': text('title').trim().isEmpty ? null : text('title'), 'body': text('body')},
    };
  }

  // === Errores ===============================================

  void _clearErrors() {
    form.show();
    for (final error in queryAll('[data-error]', element)) {
      error
        ..textContent = ''
        ..toggleAttribute('hidden', true);
    }
    for (final s in queryAll('.section-editor--invalid', element)) {
      s.classList.remove('section-editor--invalid');
    }
  }

  void _showErrors(ApiException e, List<web.Element> extraRows) {
    final fields = CatalogErrors.fields(e);
    final top = <String, String>{};
    final sectionList = queryAll(':scope > [data-section]', sections);
    web.Element? first;

    for (final MapEntry(key: path, value: message) in fields.entries) {
      final parts = path.split('.');
      final target = switch (parts) {
        ['sections', final i, final field, ...] => _errorIn(sectionList.elementAtOrNull(int.tryParse(i) ?? -1), field),
        ['extras', final i, ...] => _errorIn(extraRows.elementAtOrNull(int.tryParse(i) ?? -1), 'extra'),
        [final field] when !form.fields.containsKey(field) => query('[data-error="$field"]', element),
        _ => null,
      };
      if (target != null) {
        target
          ..textContent = message
          ..toggleAttribute('hidden', false);
        target.closest('[data-section]')?.classList.add('section-editor--invalid');
        first ??= target;
      } else if (form.fields.containsKey(parts.first)) {
        top[parts.first] = message;
      }
    }

    final general = top.isEmpty && first == null ? CatalogErrors.of(e) : 'Revisa los campos marcados.';
    form.show(fields: top, message: general);
    if (top.isEmpty) first?.scrollIntoView(web.ScrollIntoViewOptions(block: 'center', behavior: 'smooth'));
  }

  web.Element? _errorIn(web.Element? root, String field) =>
      root == null ? null : query('[data-error="$field"]', root);
}

String _input(web.Element root, String selector) {
  final element = query(selector, root);
  if (element == null) return '';
  if (element.isA<web.HTMLTextAreaElement>()) return (element as web.HTMLTextAreaElement).value;
  return (element as web.HTMLInputElement).value;
}

bool _checked(web.Element root, String selector) => (query(selector, root) as web.HTMLInputElement?)?.checked ?? false;

/// Una línea por elemento, sin las vacías.
List<String> _lines(String text) => [
      for (final line in text.split('\n'))
        if (line.trim().isNotEmpty) line.trim(),
    ];

/// Preguntas separadas por una línea en blanco: la primera línea es la
/// pregunta y el resto, la respuesta.
List<Map<String, String>> _faq(String text) => [
      for (final block in text.split(RegExp(r'\n\s*\n')))
        if (_lines(block) case [final question, ...final answer])
          {'question': question, 'answer': answer.join('\n')},
    ];
