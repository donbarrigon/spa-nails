import 'package:flutter/material.dart';
import 'package:shared/shared.dart';

import 'product_widgets.dart';

/// Las fotos de un producto. Al tocar una se ordena, se asigna a una variante
/// o se quita; [onChanged] recibe la galería completa como debe quedar.
class ProductGallery extends StatelessWidget {
  const ProductGallery({super.key, required this.product, required this.onChanged, this.enabled = true});

  final Product product;
  final ValueChanged<List<ProductImage>> onChanged;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final images = product.images;
    if (images.isEmpty) return const Text('Todavía no tiene fotos.');
    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: [
        for (final (i, image) in images.indexed)
          SizedBox(
            width: 96,
            child: Column(
              children: [
                InkWell(
                  onTap: enabled ? () => _options(context, i) : null,
                  child: Semantics(
                    button: true,
                    label: 'Opciones de la foto ${i + 1}',
                    child: ProductThumb(url: image.url, size: 96),
                  ),
                ),
                Text(
                  [if (i == 0) 'Principal', ?_variantName(image)].join(' · '),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.labelSmall,
                ),
              ],
            ),
          ),
      ],
    );
  }

  String? _variantName(ProductImage image) {
    for (final variant in product.variants) {
      if (variant.id == image.variantId && variant.name.isNotEmpty) return variant.name;
    }
    return null;
  }

  Future<void> _options(BuildContext context, int index) async {
    final images = product.images;
    final image = images[index];
    final others = [...images]..removeAt(index);
    final named = [
      for (final v in product.variants)
        if (v.name.isNotEmpty) v,
    ];

    final changed = await showModalBottomSheet<List<ProductImage>>(
      context: context,
      showDragHandle: true,
      isScrollControlled: true,
      builder: (context) {
        ListTile option(IconData icon, String label, List<ProductImage> result, {bool selected = false}) => ListTile(
          leading: Icon(icon),
          title: Text(label),
          selected: selected,
          onTap: () => Navigator.of(context).pop(result),
        );
        ProductImage of(String? variantId) => ProductImage(path: image.path, url: image.url, variantId: variantId);

        return SafeArea(
          child: ListView(
            shrinkWrap: true,
            children: [
              if (index > 0) ...[
                option(Icons.star_outline, 'Hacer principal', [image, ...others]),
                option(Icons.arrow_back, 'Mover antes', [...others]..insert(index - 1, image)),
              ],
              if (index < images.length - 1)
                option(Icons.arrow_forward, 'Mover después', [...others]..insert(index + 1, image)),
              if (named.isNotEmpty) ...[
                option(
                  Icons.photo_outlined,
                  'Es de todo el producto',
                  [...images]..[index] = of(null),
                  selected: image.variantId == null,
                ),
                for (final variant in named)
                  option(
                    Icons.palette_outlined,
                    'Es de ${variant.name}',
                    [...images]..[index] = of(variant.id),
                    selected: image.variantId == variant.id,
                  ),
              ],
              option(Icons.delete_outline, 'Quitar foto', others),
            ],
          ),
        );
      },
    );
    if (changed != null) onChanged(changed);
  }
}
