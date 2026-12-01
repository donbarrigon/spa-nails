import 'package:client/client.dart';
import 'package:web/web.dart' as web;

import '../components/message_banner.dart';
import '../components/snack_bar.dart';
import '../core/page.dart';

/// Lista del catálogo: las flechas suben o bajan un servicio y el orden nuevo
/// se guarda al momento. Si falla, vuelve al orden anterior.
void initCatalogList() {
  final list = query('#service-rows');
  if (list == null) return;
  final error = MessageBanner.byId('catalog-error');
  var saving = false;

  List<web.Element> rows() => queryAll(':scope > .service-row', list);

  void syncButtons() {
    final all = rows();
    for (final (i, row) in all.indexed) {
      query('[data-move="up"]', row)!.toggleAttribute('disabled', i == 0);
      query('[data-move="down"]', row)!.toggleAttribute('disabled', i == all.length - 1);
    }
  }

  list.onClick.listen((event) async {
    final button = (event.target as web.Element?)?.closest('[data-move]');
    if (button == null || saving) return;
    final row = button.closest('.service-row')!;
    final up = button.getAttribute('data-move') == 'up';
    final sibling = up ? row.previousElementSibling : row.nextElementSibling;
    if (sibling == null) return;

    final before = rows();
    up ? list.insertBefore(row, sibling) : list.insertBefore(sibling, row);
    syncButtons();
    (button as web.HTMLElement).focus();

    saving = true;
    row.setAttribute('aria-busy', 'true');
    error.message = null;
    try {
      final ids = [for (final r in rows()) r.getAttribute('data-id')];
      await api('/api/admin/catalog/services/order', method: 'PUT', body: {'ids': ids});
      showSnackBar('Orden guardado');
    } on ApiException catch (e) {
      for (final r in before) {
        list.appendChild(r);
      }
      syncButtons();
      error.message = CatalogErrors.of(e);
    } finally {
      saving = false;
      row.removeAttribute('aria-busy');
    }
  });

  syncButtons();
}
