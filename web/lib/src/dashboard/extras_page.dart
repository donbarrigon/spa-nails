import 'package:client/client.dart';
import 'package:web/web.dart' as web;

import '../components/snack_bar.dart';
import '../core/form_view.dart';
import '../core/page.dart';

/// Extras del catálogo: el formulario crea uno nuevo o edita el elegido en la
/// lista; el ícono de borrar lo elimina.
void initExtrasPage() {
  final element = query('#extra-form');
  if (element == null) return;
  final form = FormView(element, errorId: 'extra-error');
  final title = query('#extra-form-title', element)!;
  final active = query('input[name="active"]', element)! as web.HTMLInputElement;

  void fill(web.Element? row) {
    String data(String name) => row?.getAttribute('data-$name') ?? '';
    element.setAttribute('data-id', data('id'));
    title.textContent = row == null ? 'Nuevo extra' : 'Editar ${data('name')}';
    form.fields['name']!.value = data('name');
    form.fields['description']!.value = data('description');
    form.fields['category']!.value = data('category');
    form.fields['suggested_price']!.value = data('price');
    form.fields['suggested_duration_min']!.value = data('duration');
    active.checked = row == null || data('active') == 'true';
    form.show();
  }

  query('[data-action="cancel-extra"]', element)?.onClick.listen((_) => fill(null));

  web.EventStreamProviders.clickEvent.forTarget(web.document).listen((event) async {
    final button = (event.target as web.Element?)?.closest('[data-extra-action]');
    if (button == null) return;
    final row = button.closest('[data-id]')!;
    switch (button.getAttribute('data-extra-action')) {
      case 'edit':
        fill(row);
        element.scrollIntoView(web.ScrollIntoViewOptions(behavior: 'smooth'));
        form.fields['name']!.focus();
      case 'delete':
        if (!web.window.confirm('¿Eliminar "${row.getAttribute('data-name')}"? Deja de mostrarse en los servicios que lo ofrecen.')) {
          return;
        }
        try {
          await api('/api/admin/catalog/extras/${row.getAttribute('data-id')}', method: 'DELETE');
          row.remove();
          if (element.getAttribute('data-id') == row.getAttribute('data-id')) fill(null);
          showSnackBar('Extra eliminado');
        } on ApiException catch (e) {
          form.show(message: CatalogErrors.of(e));
        }
    }
  });

  form.onSubmit.listen((_) async {
    final id = element.getAttribute('data-id') ?? '';
    final body = {
      'name': form.value('name'),
      'description': form.value('description'),
      'category': form.value('category'),
      'suggested_price': int.tryParse(form.value('suggested_price').trim()) ?? -1,
      'suggested_duration_min': int.tryParse(form.value('suggested_duration_min').trim()) ?? 0,
      'active': active.checked,
    };
    form
      ..show()
      ..busy = true;
    try {
      if (id.isEmpty) {
        await api('/api/admin/catalog/extras', body: body);
      } else {
        await api('/api/admin/catalog/extras/$id', method: 'PUT', body: body);
      }
      // La lista se arma en el servidor: recarga para verla al día.
      web.window.location.reload();
    } on ApiException catch (e) {
      form.show(fields: CatalogErrors.fields(e), message: CatalogErrors.of(e));
      form.busy = false;
    }
  });
}
