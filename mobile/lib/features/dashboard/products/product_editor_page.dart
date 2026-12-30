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
import '../../../core/deps.dart';
import '../widgets/dashboard_views.dart';
import '../widgets/barcode_scanner.dart';
import 'product_gallery.dart';
import 'product_widgets.dart';

/// Crear o editar un producto: sus datos, variantes, fotos y publicarlo.
/// [products] son los que ya existen, para avisar si se está repitiendo.
class ProductEditorPage extends StatefulWidget {
  const ProductEditorPage({super.key, this.product, this.products = const [], this.barcode = ''});

  final Product? product;
  final List<Product> products;

  /// El código de barras de un producto nuevo, si ya se escaneó.
  final String barcode;

  @override
  State<ProductEditorPage> createState() => _ProductEditorPageState();
}

/// Los campos de una variante en el formulario.
class _VariantFields {
  _VariantFields([ProductVariant variant = const ProductVariant()])
    : id = variant.id,
      name = TextEditingController(text: variant.name),
      barcode = TextEditingController(text: variant.barcode),
      price = TextEditingController(text: variant.price == 0 ? '' : '${variant.price}');

  String? id;
  final TextEditingController name;
  final TextEditingController barcode;
  final TextEditingController price;

  ProductVariant get value => ProductVariant(
    id: id,
    name: name.text.trim(),
    barcode: barcode.text.trim(),
    price: int.tryParse(price.text) ?? 0,
  );

  void dispose() {
    name.dispose();
    barcode.dispose();
    price.dispose();
  }
}

class _ProductEditorPageState extends State<ProductEditorPage> {
  late Product? _saved = widget.product;
  late final _name = TextEditingController(text: _saved?.name);
  late final _brand = TextEditingController(text: _saved?.brand);
  late final _category = TextEditingController(text: _saved?.category);
  late final _description = TextEditingController(text: _saved?.description);
  final _brandFocus = FocusNode();
  final _categoryFocus = FocusNode();
  late var _forSale = _saved?.forSale ?? true;
  late var _internalUse = _saved?.internalUse ?? false;
  late var _taxRate = _saved?.taxRate ?? 0;
  late final _expected = TextEditingController(
    text: (_saved?.expectedServices ?? 0) == 0 ? '' : '${_saved!.expectedServices}',
  );
  late final _serviceIds = {...?_saved?.serviceIds};

  /// Solo se piden si el producto es de uso interno.
  late final Future<List<Service>> _services = AppDeps.of(context).catalogAdminApi.services();
  late final _variants = [
    for (final v in _saved?.variants ?? [ProductVariant(barcode: widget.barcode)]) _VariantFields(v),
  ];
  Map<String, String> _fields = const {};
  String? _error;
  var _busy = false;

  StoreAdminApi get _api => AppDeps.of(context).storeAdminApi;

  @override
  void dispose() {
    for (final controller in [_name, _brand, _category, _description, _expected]) {
      controller.dispose();
    }
    _brandFocus.dispose();
    _categoryFocus.dispose();
    for (final variant in _variants) {
      variant.dispose();
    }
    super.dispose();
  }

  Future<bool> _run(Future<Product> Function() action, String done) async {
    setState(() {
      _busy = true;
      _error = null;
      _fields = const {};
    });
    try {
      final saved = await action();
      if (!mounted) return false;
      setState(() => _saved = saved);
      showMessage(context, done);
      return true;
    } on ApiException catch (e) {
      if (!mounted) return false;
      setState(() {
        _fields = e.fields;
        _error = e.fields.isEmpty ? ApiErrors.of(e) : 'Revisa los campos marcados.';
      });
      return false;
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _save() async {
    final product = Product(
      name: _name.text.trim(),
      brand: _brand.text.trim(),
      category: _category.text.trim(),
      description: _description.text.trim(),
      forSale: _forSale,
      internalUse: _internalUse,
      expectedServices: int.tryParse(_expected.text) ?? 0,
      serviceIds: [..._serviceIds],
      taxRate: _taxRate,
      variants: [for (final v in _variants) v.value],
    );
    if (!await _run(() => _api.saveProduct(product, id: _saved?.id), 'Guardamos el producto.')) return;
    // Las variantes nuevas ya tienen ID; la marca y la categoría pueden
    // volver escritas como en otro producto.
    for (final (i, variant) in _saved!.variants.indexed) {
      _variants[i].id = variant.id;
    }
    _brand.text = _saved!.brand;
    _category.text = _saved!.category;
  }

  Future<void> _removeVariant(int index) async {
    final variant = _variants[index];
    if (variant.id != null &&
        !await confirm(
          context,
          title: 'Quitar variante',
          message: 'Al guardar, "${variant.name.text}" va a la papelera.',
          action: 'Quitar',
        )) {
      return;
    }
    if (!mounted) return;
    setState(() {
      _variants.removeAt(index);
      // Los errores van por posición: ya no corresponden.
      _fields = const {};
    });
    WidgetsBinding.instance.addPostFrameCallback((_) => variant.dispose());
  }

  Future<void> _addImages() async {
    final files = await ImagePicker().pickMultiImage(maxWidth: 2000, maxHeight: 2000, imageQuality: 85);
    if (files.isEmpty || !mounted) return;
    await _run(() async {
      var saved = _saved!;
      for (final file in files) {
        saved = await _api.addProductImage(saved.id, await file.readAsBytes(), file.name);
        // Si una falla, las anteriores ya quedaron en la galería.
        if (mounted) setState(() => _saved = saved);
      }
      return saved;
    }, files.length == 1 ? 'Agregamos la foto.' : 'Agregamos las fotos.');
  }

  Future<void> _delete() async {
    if (!await confirm(
      context,
      title: 'Mandar a la papelera',
      message: '"${_saved!.name}" sale de la tienda. Se puede recuperar desde la papelera.',
      action: 'Mandar',
    )) {
      return;
    }
    if (!mounted) return;
    try {
      await _api.deleteProduct(_saved!.id);
      if (mounted) Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) showMessage(context, errorMessage(e));
    }
  }

  Set<String> _used(String Function(Product) field) => {
    for (final product in widget.products)
      if (field(product).isNotEmpty) field(product),
  };

  @override
  Widget build(BuildContext context) {
    final saved = _saved;
    final text = Theme.of(context).textTheme;
    final errorStyle = TextStyle(color: Theme.of(context).colorScheme.error);
    final similar = saved == null ? similarProducts(_name.text, widget.products) : const <Product>[];
    final imageError = _fields['image'];
    return Scaffold(
      appBar: AppTopBar(title: saved == null ? 'Nuevo producto' : saved.name),
      body: PageBody(
        spacing: 12,
        children: [
          AppTextField(
            label: 'Nombre',
            controller: _name,
            maxLength: 120,
            textCapitalization: TextCapitalization.sentences,
            error: _fields['name'],
            onChanged: (_) => setState(() {}),
          ),
          if (similar.isNotEmpty)
            Text(
              'Ya existe algo parecido: ${similar.take(3).map((p) => p.name).join(', ')}. '
              'Si es otro tono o tamaño, agrégalo como variante.',
              style: errorStyle,
            ),
          SuggestField(
            label: 'Marca',
            hint: 'Opcional',
            controller: _brand,
            focusNode: _brandFocus,
            options: _used((p) => p.brand),
            maxLength: 60,
            error: _fields['brand'],
          ),
          SuggestField(
            label: 'Categoría',
            hint: 'Esmaltes, removedores, limas...',
            controller: _category,
            focusNode: _categoryFocus,
            options: _used((p) => p.category),
            maxLength: 40,
            error: _fields['category'],
          ),
          TextField(
            controller: _description,
            minLines: 4,
            maxLines: 10,
            maxLength: 5000,
            textCapitalization: TextCapitalization.sentences,
            decoration: InputDecoration(
              labelText: 'Descripción',
              hintText: 'Características, contenido, modo de uso...',
              alignLabelWithHint: true,
              counterText: '',
              errorText: _fields['description'],
            ),
          ),
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Se vende en la tienda'),
            value: _forSale,
            onChanged: (value) => setState(() => _forSale = value),
          ),
          if (_forSale)
            DropdownButtonFormField<int>(
              initialValue: _taxRate,
              decoration: InputDecoration(
                labelText: 'IVA',
                helperText: 'Solo se cobra con el IVA encendido en Configuración.',
                errorText: _fields['tax_rate'],
              ),
              items: [for (final rate in taxRates) DropdownMenuItem(value: rate, child: Text('$rate %'))],
              onChanged: (rate) => setState(() => _taxRate = rate ?? 0),
            ),
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Uso interno del spa'),
            subtitle: const Text('Se gasta en los servicios.'),
            value: _internalUse,
            onChanged: (value) => setState(() => _internalUse = value),
          ),
          if (_internalUse) ..._yield(text),
          if (_fields['for_sale'] case final error?) Text(error, style: errorStyle),
          const Divider(),
          Text('Variantes', style: text.titleMedium),
          Text(
            _variants.length == 1
                ? 'Si viene en varios tonos o tamaños, agrega una variante por cada uno.'
                : 'Cada tono o tamaño lleva su código de barras y su precio.',
            style: text.bodySmall,
          ),
          for (final (i, variant) in _variants.indexed) _variantCard(i, variant),
          if (_fields['variants'] case final error?) Text(error, style: errorStyle),
          AppButton.outlined(
            label: 'Agregar variante',
            icon: Icons.add,
            onPressed: _busy ? null : () => setState(() => _variants.add(_VariantFields())),
          ),
          if (_error case final error?) MessageBanner(error),
          AppButton(label: 'Guardar', onPressed: _busy ? null : _save),
          const Divider(),
          Text('Fotos', style: text.titleMedium),
          if (saved == null)
            Text('Guarda el producto para agregarle fotos.', style: text.bodySmall)
          else ...[
            ProductGallery(
              product: saved,
              enabled: !_busy,
              onChanged: (images) => _run(() => _api.saveProductImages(saved.id, images), 'Guardamos las fotos.'),
            ),
            if (imageError != null) Text(imageError, style: errorStyle),
            AppButton.outlined(
              label: 'Agregar fotos',
              icon: Icons.add_photo_alternate_outlined,
              onPressed: _busy ? null : _addImages,
            ),
            const Divider(),
            if (saved.forSale && userCan(context, 'products.publish'))
              AppButton.outlined(
                label: saved.publishedAt == null ? 'Publicar en la tienda' : 'Quitar de la tienda',
                onPressed: _busy
                    ? null
                    : () => _run(
                        () => _api.publishProduct(saved.id, publish: saved.publishedAt == null),
                        saved.publishedAt == null ? 'Publicamos el producto.' : 'Lo quitamos de la tienda.',
                      ),
              ),
            if (userCan(context, 'products.delete'))
              AppButton.text(label: 'Mandar a la papelera', onPressed: _busy ? null : _delete),
          ],
          const SizedBox(height: 32),
        ],
      ),
    );
  }

  /// Cuánto debería rendir un envase y qué servicios lo gastan.
  List<Widget> _yield(TextTheme text) => [
    AppTextField(
      label: 'Servicios que debería rendir un envase',
      hint: 'Opcional',
      helper: 'Si rinde mucho menos, sale marcado en Insumos.',
      controller: _expected,
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(4)],
      error: _fields['expected_services'],
    ),
    Text(
      _serviceIds.isEmpty ? 'Se gasta en todos los servicios. Elige solo algunos:' : 'Se gasta en estos servicios:',
      style: text.bodySmall,
    ),
    FutureBuilder(
      future: _services,
      builder: (context, snapshot) => switch (snapshot) {
        AsyncSnapshot(hasError: true, :final error) => Text(errorMessage(error!)),
        AsyncSnapshot(:final data?) => Wrap(
          spacing: 8,
          runSpacing: 4,
          children: [
            for (final service in data)
              FilterChip(
                label: Text(service.draft.name),
                selected: _serviceIds.contains(service.id),
                onSelected: (on) => setState(() => on ? _serviceIds.add(service.id) : _serviceIds.remove(service.id)),
              ),
          ],
        ),
        _ => const LinearProgressIndicator(),
      },
    ),
  ];

  Widget _variantCard(int i, _VariantFields variant) => Card(
    key: ObjectKey(variant),
    margin: EdgeInsets.zero,
    child: Padding(
      padding: const EdgeInsets.all(12),
      child: Column(
        spacing: 12,
        children: [
          Row(
            children: [
              Expanded(
                child: AppTextField(
                  label: 'Tono, tamaño o presentación',
                  hint: _variants.length == 1 ? 'Opcional si solo hay una' : null,
                  controller: variant.name,
                  maxLength: 60,
                  textCapitalization: TextCapitalization.sentences,
                  error: _fields['variants.$i.name'],
                ),
              ),
              if (_variants.length > 1)
                IconButton(
                  tooltip: 'Quitar variante',
                  icon: const Icon(Icons.close),
                  onPressed: _busy ? null : () => _removeVariant(i),
                ),
            ],
          ),
          AppTextField(
            label: 'Código de barras',
            hint: 'Opcional',
            controller: variant.barcode,
            maxLength: 32,
            error: _fields['variants.$i.barcode'],
            suffix: ScanButton(onScanned: (code) => variant.barcode.text = code),
          ),
          AppTextField(
            label: 'Precio de venta (pesos)',
            controller: variant.price,
            keyboardType: TextInputType.number,
            inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(9)],
            error: _fields['variants.$i.price'],
          ),
        ],
      ),
    ),
  );
}
