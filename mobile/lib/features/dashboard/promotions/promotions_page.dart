import 'package:client/client.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:image_picker/image_picker.dart';
import 'package:shared/shared.dart';

import '../../../components/app_button.dart';
import '../../../components/app_text_field.dart';
import '../../../components/app_top_bar.dart';
import '../../../components/message_banner.dart';
import '../../../components/page_body.dart';
import '../../../components/status_chip.dart';
import '../../../core/api.dart';
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import 'promotion_fields.dart';

/// Las promociones: publicadas y vigentes, sus servicios llevan la insignia
/// Promo y el precio tachado, y salen en el inicio y en el aviso al entrar.
class PromotionsPage extends StatefulWidget {
  const PromotionsPage({super.key});

  @override
  State<PromotionsPage> createState() => _PromotionsPageState();
}

class _PromotionsPageState extends State<PromotionsPage> {
  late Future<List<Promotion>> _promotions = _load();

  Future<List<Promotion>> _load() => AppDeps.of(context).billingAdminApi.promotions();

  void _reload() => setState(() {
    _promotions = _load();
  });

  Future<void> _edit([Promotion? promotion]) async {
    await Navigator.of(context)
        .push(MaterialPageRoute<void>(builder: (_) => PromotionEditorPage(promotion: promotion)));
    _reload();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: const AppTopBar(title: 'Promociones', showMenu: true),
    floatingActionButton: userCan(context, 'promotions.create')
        ? FloatingActionButton.extended(icon: const Icon(Icons.add), label: const Text('Nueva'), onPressed: _edit)
        : null,
    body: FutureBuilder(
      future: _promotions,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => FailureView(message: errorMessage(error!), onRetry: _reload),
        AsyncSnapshot(data: []) => const EmptyView(
          icon: Icons.local_offer_outlined,
          message: 'Todavía no hay promociones.',
        ),
        AsyncSnapshot(:final data?) => PageBody(
          spacing: 8,
          children: [
            for (final promotion in data)
              Card(
                margin: EdgeInsets.zero,
                child: ListTile(
                  title: Text(promotion.title),
                  subtitle: Text(
                    '${promotion.kind.describe(promotion.value, formatMoney)} · '
                    '${formatLongDay(promotion.startsAt)} a ${formatLongDay(dayOfEnd(promotion.endsAt), utc: false)}',
                  ),
                  trailing: _PromotionChip(promotion),
                  onTap: userCan(context, 'promotions.update') ? () => _edit(promotion) : null,
                ),
              ),
            const SizedBox(height: 64),
          ],
        ),
        _ => const Center(child: CircularProgressIndicator()),
      },
    ),
  );
}

class _PromotionChip extends StatelessWidget {
  const _PromotionChip(this.promotion);

  final Promotion promotion;

  @override
  Widget build(BuildContext context) => switch (promotion) {
    Promotion(active: true) => const StatusChip(label: 'Vigente', tone: StatusTone.success),
    Promotion(publishedAt: null) => const StatusChip(label: 'Borrador', tone: StatusTone.neutral),
    _ => const StatusChip(label: 'Publicada', tone: StatusTone.warning),
  };
}

/// Crear o editar una promoción, su imagen y publicarla.
class PromotionEditorPage extends StatefulWidget {
  const PromotionEditorPage({super.key, this.promotion});

  final Promotion? promotion;

  @override
  State<PromotionEditorPage> createState() => _PromotionEditorPageState();
}

class _PromotionEditorPageState extends State<PromotionEditorPage> {
  late Promotion? _saved = widget.promotion;
  late final _title = TextEditingController(text: _saved?.title);
  late final _description = TextEditingController(text: _saved?.description);
  late final _value = TextEditingController(text: _saved == null ? '' : '${_saved!.value}');
  late var _kind = _saved?.kind ?? DiscountKind.percent;
  late var _services = _saved?.serviceIds ?? const <String>[];
  late DateTime? _start = _saved == null ? null : toLocal(_saved!.startsAt);
  late DateTime? _end = _saved == null ? null : dayOfEnd(_saved!.endsAt);
  late DateTime? _pinned = _saved?.pinnedUntil == null ? null : dayOfEnd(_saved!.pinnedUntil!);
  Map<String, String> _fields = const {};
  String? _error;
  var _busy = false;

  BillingAdminApi get _api => AppDeps.of(context).billingAdminApi;

  @override
  void dispose() {
    _title.dispose();
    _description.dispose();
    _value.dispose();
    super.dispose();
  }

  Future<void> _run(Future<Promotion> Function() action, String done) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final saved = await action();
      if (!mounted) return;
      setState(() {
        _saved = saved;
        _fields = const {};
      });
      showMessage(context, done);
    } on ApiException catch (e) {
      setState(() {
        _fields = e.fields;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : null;
      });
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _save() async {
    final start = _start, end = _end;
    if (start == null || end == null) {
      setState(
        () => _fields = {
          if (start == null) 'starts_at': 'Elige el inicio.',
          if (end == null) 'ends_at': 'Elige el final.',
        },
      );
      return;
    }
    final promotion = Promotion(
      id: _saved?.id ?? '',
      title: _title.text.trim(),
      description: _description.text.trim(),
      serviceIds: _services,
      kind: _kind,
      value: int.tryParse(_value.text) ?? 0,
      startsAt: startOfDay(start),
      endsAt: endOfDay(end),
      pinnedUntil: _pinned == null ? null : endOfDay(_pinned!),
    );
    await _run(() => _api.savePromotion(promotion, id: _saved?.id), 'Guardamos la promoción.');
  }

  Future<void> _pickImage() async {
    final file = await ImagePicker().pickImage(
      source: ImageSource.gallery,
      maxWidth: 2000,
      maxHeight: 2000,
      imageQuality: 85,
    );
    if (file == null) return;
    final bytes = await file.readAsBytes();
    await _run(() => _api.uploadPromotionImage(_saved!.id, bytes, file.name), 'Cambiamos la imagen.');
  }

  Future<void> _delete() async {
    if (!await confirm(
      context,
      title: 'Mandar a la papelera',
      message: '"${_saved!.title}" deja de mostrarse. Las citas ya reservadas conservan su descuento.',
      action: 'Mandar',
    )) {
      return;
    }
    try {
      await _api.deletePromotion(_saved!.id);
      if (mounted) Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final saved = _saved;
    return Scaffold(
      appBar: AppTopBar(title: saved == null ? 'Nueva promoción' : saved.title),
      body: PageBody(
        spacing: 12,
        children: [
          AppTextField(label: 'Título', controller: _title, maxLength: 80, error: _fields['title']),
          AppTextField(
            label: 'Descripción',
            hint: 'Opcional',
            controller: _description,
            maxLength: 1000,
            error: _fields['description'],
          ),
          ServicePicker(
            selected: _services,
            onChanged: (ids) => setState(() => _services = ids),
            error: _fields['service_ids'],
          ),
          DropdownButtonFormField<DiscountKind>(
            initialValue: _kind,
            decoration: InputDecoration(labelText: 'Tipo', errorText: _fields['kind']),
            items: [for (final k in DiscountKind.values) DropdownMenuItem(value: k, child: Text(k.label))],
            onChanged: (k) => setState(() => _kind = k ?? _kind),
          ),
          AppTextField(
            label: switch (_kind) {
              DiscountKind.percent => 'Porcentaje',
              DiscountKind.amount => 'Pesos de descuento',
              DiscountKind.price => 'Precio especial (pesos)',
            },
            controller: _value,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
            error: _fields['value'],
          ),
          DateButton(label: 'Desde', value: _start, onChanged: (d) => setState(() => _start = d)),
          if (_fields['starts_at'] case final e?) Text(e, style: TextStyle(color: Theme.of(context).colorScheme.error)),
          DateButton(label: 'Hasta', value: _end, onChanged: (d) => setState(() => _end = d)),
          if (_fields['ends_at'] case final e?) Text(e, style: TextStyle(color: Theme.of(context).colorScheme.error)),
          DateButton(
            label: 'Mostrar primero hasta',
            value: _pinned,
            clearable: true,
            onChanged: (d) => setState(() => _pinned = d),
          ),
          if (_fields['pinned_until'] case final e?)
            Text(e, style: TextStyle(color: Theme.of(context).colorScheme.error)),
          if (_error case final error?) MessageBanner(error),
          AppButton(label: 'Guardar', onPressed: _busy ? null : _save),
          if (saved != null) ...[
            const Divider(),
            if (saved.imageUrl.isNotEmpty)
              ClipRRect(
                borderRadius: BorderRadius.circular(12),
                child: Image.network(backendUrl(saved.imageUrl)!, height: 160, fit: BoxFit.cover),
              ),
            Wrap(
              spacing: 8,
              children: [
                AppButton.outlined(
                  label: saved.imageUrl.isEmpty ? 'Agregar imagen' : 'Cambiar imagen',
                  icon: Icons.image_outlined,
                  expand: false,
                  onPressed: _busy ? null : _pickImage,
                ),
                if (saved.imageUrl.isNotEmpty)
                  AppButton.text(
                    label: 'Quitar imagen',
                    onPressed: _busy
                        ? null
                        : () => _run(() => _api.deletePromotionImage(saved.id), 'Quitamos la imagen.'),
                  ),
              ],
            ),
            if (userCan(context, 'promotions.publish'))
              AppButton.outlined(
                label: saved.publishedAt == null ? 'Publicar' : 'Quitar de la vista',
                onPressed: _busy
                    ? null
                    : () => _run(
                        () => _api.publishPromotion(saved.id, publish: saved.publishedAt == null),
                        saved.publishedAt == null ? 'Publicamos la promoción.' : 'La quitamos de la vista.',
                      ),
              ),
            if (userCan(context, 'promotions.delete'))
              AppButton.text(label: 'Mandar a la papelera', onPressed: _busy ? null : _delete),
          ],
          const SizedBox(height: 32),
        ],
      ),
    );
  }
}
