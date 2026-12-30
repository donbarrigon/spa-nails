import 'bson.dart';

/// Fondo de la paleta para la tarjeta sin imagen.
enum CardBackground {
  rose('Rosa'),
  nude('Nude'),
  lilac('Lila'),
  mint('Menta'),
  gold('Dorado');

  const CardBackground(this.label);

  final String label;

  static CardBackground parse(Object? value) =>
      values.firstWhere((b) => b.name == value, orElse: () => CardBackground.rose);
}

/// Insignia manual de la tarjeta. "Promo" no va aquí: sale sola de una promoción.
enum CardBadge {
  isNew('new', 'Nuevo'),
  popular('popular', 'Popular');

  const CardBadge(this.value, this.label);

  final String value;
  final String label;

  static CardBadge? tryParse(Object? value) => values.where((b) => b.value == value).firstOrNull;
}

/// Tipo de una sección del detalle de un servicio.
enum SectionType {
  process('Proceso'),
  extras('Extras'),
  recommended('Recomendados'),
  includes('Incluye / no incluye'),
  aftercare('Cuidados'),
  warnings('Advertencias'),
  faq('Preguntas frecuentes'),

  /// Espera la subida de imágenes del catálogo: no se puede agregar todavía.
  gallery('Galería'),
  text('Texto libre');

  const SectionType(this.label);

  final String label;

  /// Las que se pueden agregar desde el editor.
  static List<SectionType> get editable => values.where((t) => t != gallery).toList();

  static SectionType parse(Object? value) =>
      values.firstWhere((t) => t.name == value, orElse: () => throw FormatException('Invalid section: $value'));
}

final class FaqItem {
  const FaqItem({required this.question, required this.answer});

  final String question;
  final String answer;

  factory FaqItem.fromJson(Map<String, Object?> json) =>
      FaqItem(question: json['question'] as String? ?? '', answer: json['answer'] as String? ?? '');

  Map<String, Object?> toJson() => {'question': question, 'answer': answer};
}

/// Un bloque del detalle. Cada tipo usa solo sus campos; [toJson] manda solo
/// esos, igual que el backend.
final class Section {
  const Section({
    required this.type,
    this.title = '',
    this.steps = const [],
    this.serviceIds = const [],
    this.included = const [],
    this.excluded = const [],
    this.text = '',
    this.lastsDays,
    this.touchUpDays,
    this.items = const [],
    this.faq = const [],
  });

  final SectionType type;

  /// Obligatorio en proceso, extras y recomendados; opcional en texto libre.
  final String title;
  final List<String> steps;
  final List<String> serviceIds;
  final List<String> included;
  final List<String> excluded;

  /// Recomendaciones de cuidados, o el cuerpo del texto libre (Markdown limitado).
  final String text;
  final int? lastsDays;
  final int? touchUpDays;

  /// Advertencias.
  final List<String> items;
  final List<FaqItem> faq;

  factory Section.fromJson(Map<String, Object?> json) {
    final type = SectionType.parse(json['type']);
    return Section(
      type: type,
      title: json['title'] as String? ?? '',
      steps: _strings(json['steps']),
      serviceIds: _strings(json['service_ids']),
      included: _strings(json['included']),
      excluded: _strings(json['excluded']),
      text: (json['text'] ?? json['body']) as String? ?? '',
      lastsDays: json['lasts_days'] as int?,
      touchUpDays: json['touch_up_days'] as int?,
      items: type == SectionType.warnings ? _strings(json['items']) : const [],
      faq: type == SectionType.faq
          ? [
              for (final item in json['items'] as List<Object?>? ?? const [])
                FaqItem.fromJson(item! as Map<String, Object?>),
            ]
          : const [],
    );
  }

  Map<String, Object?> toJson() => {
    'type': type.name,
    ...switch (type) {
      SectionType.process => {'title': title, 'steps': steps},
      SectionType.extras => {'title': title},
      SectionType.recommended => {'title': title, 'service_ids': serviceIds},
      SectionType.includes => {'included': included, 'excluded': excluded},
      SectionType.aftercare => {'text': text, 'lasts_days': lastsDays, 'touch_up_days': touchUpDays},
      SectionType.warnings => {'items': items},
      SectionType.faq => {
        'items': [for (final item in faq) item.toJson()],
      },
      SectionType.gallery => {'images': <String>[]},
      SectionType.text => {'title': title.isEmpty ? null : title, 'body': text},
    },
  };
}

/// Un extra que ofrece el servicio, con su propio precio y duración.
final class ServiceExtra {
  const ServiceExtra({required this.extraId, required this.price, required this.durationMin, this.active = true});

  final String extraId;
  final int price;
  final int durationMin;
  final bool active;

  factory ServiceExtra.fromJson(Map<String, Object?> json) => ServiceExtra(
    extraId: readId(json['extra_id']),
    price: json['price'] as int? ?? 0,
    durationMin: json['duration_min'] as int? ?? 0,
    active: json['active'] as bool? ?? true,
  );

  Map<String, Object?> toJson() => {'extra_id': extraId, 'price': price, 'duration_min': durationMin, 'active': active};
}

/// Cómo se ven la tarjeta del catálogo y la página del detalle.
final class ServiceCard {
  const ServiceCard({
    this.image,
    this.background = CardBackground.rose,
    this.badge,
    this.featured = false,
    this.pageImage,
    this.pageBackground,
  });

  /// Imagen del banner (cabecera del detalle y tarjeta): ruta en el disco
  /// público del backend. Sin imagen se usa [background].
  final String? image;
  final CardBackground background;
  final CardBadge? badge;
  final bool featured;

  /// Imagen de fondo de la página del detalle; gana sobre [pageBackground].
  final String? pageImage;

  /// Color de fondo de la página; `null` = el fondo normal.
  final CardBackground? pageBackground;

  factory ServiceCard.fromJson(Map<String, Object?> json) => ServiceCard(
    image: json['image'] as String?,
    background: CardBackground.parse(json['background']),
    badge: CardBadge.tryParse(json['badge']),
    featured: json['featured'] as bool? ?? false,
    pageImage: json['page_image'] as String?,
    pageBackground: json['page_background'] == null ? null : CardBackground.parse(json['page_background']),
  );
}

/// Todo lo que se edita y se publica de un servicio. [toJson] es el body del
/// borrador (las imágenes se suben aparte).
final class ServiceContent {
  const ServiceContent({
    this.name = '',
    this.shortDescription = '',
    this.price = 0,
    this.taxRate = 0,
    this.durationMin = 60,
    this.category = '',
    this.card = const ServiceCard(),
    this.extras = const [],
    this.sections = const [],
    this.active = true,
  });

  final String name;
  final String shortDescription;

  /// En pesos colombianos, sin decimales.
  final int price;

  /// El porcentaje de IVA (0, 5 o 19); solo se cobra con el IVA encendido.
  final int taxRate;
  final int durationMin;
  final String category;
  final ServiceCard card;
  final List<ServiceExtra> extras;
  final List<Section> sections;

  /// En false lo oculta del catálogo aunque esté publicado.
  final bool active;

  factory ServiceContent.fromJson(Map<String, Object?> json) => ServiceContent(
    name: json['name'] as String? ?? '',
    shortDescription: json['short_description'] as String? ?? '',
    price: json['price'] as int? ?? 0,
    taxRate: json['tax_rate'] as int? ?? 0,
    durationMin: json['duration_min'] as int? ?? 0,
    category: json['category'] as String? ?? '',
    card: ServiceCard.fromJson(json['card'] as Map<String, Object?>? ?? const {}),
    extras: [
      for (final e in json['extras'] as List<Object?>? ?? const []) ServiceExtra.fromJson(e! as Map<String, Object?>),
    ],
    sections: [
      for (final s in json['sections'] as List<Object?>? ?? const []) Section.fromJson(s! as Map<String, Object?>),
    ],
    active: json['active'] as bool? ?? true,
  );

  Map<String, Object?> toJson() => {
    'name': name,
    'short_description': shortDescription,
    'price': price,
    'tax_rate': taxRate,
    'duration_min': durationMin,
    'category': category,
    'background': card.background.name,
    'badge': card.badge?.value,
    'featured': card.featured,
    'page_background': card.pageBackground?.name,
    'extras': [for (final extra in extras) extra.toJson()],
    'sections': [for (final section in sections) section.toJson()],
    'active': active,
  };
}

/// Un servicio del dashboard: el borrador que se edita y lo publicado.
final class Service {
  const Service({
    required this.id,
    required this.draft,
    this.published,
    this.publishedAt,
    this.position = 0,
    this.hasUnpublishedChanges = true,
  });

  final String id;
  final ServiceContent draft;

  /// Lo que ven los clientes; `null` si nunca se publicó.
  final ServiceContent? published;
  final DateTime? publishedAt;
  final int position;
  final bool hasUnpublishedChanges;

  factory Service.fromJson(Map<String, Object?> json) => Service(
    id: readId(json['id']),
    draft: ServiceContent.fromJson(json['draft']! as Map<String, Object?>),
    published: switch (json['published']) {
      final Map<String, Object?> published => ServiceContent.fromJson(published),
      _ => null,
    },
    publishedAt: readDateOrNull(json['published_at']),
    position: json['position'] as int? ?? 0,
    hasUnpublishedChanges: json['has_unpublished_changes'] as bool? ?? true,
  );
}

/// Un extra del catálogo. El precio y la duración son sugeridos: cada servicio
/// pone los suyos.
final class Extra {
  const Extra({
    required this.id,
    required this.name,
    this.description = '',
    required this.category,
    this.suggestedPrice = 0,
    this.suggestedDurationMin = 0,
    this.active = true,
  });

  final String id;
  final String name;
  final String description;
  final String category;
  final int suggestedPrice;
  final int suggestedDurationMin;
  final bool active;

  factory Extra.fromJson(Map<String, Object?> json) => Extra(
    id: readId(json['id']),
    name: json['name'] as String,
    description: json['description'] as String? ?? '',
    category: json['category'] as String? ?? '',
    suggestedPrice: json['suggested_price'] as int? ?? 0,
    suggestedDurationMin: json['suggested_duration_min'] as int? ?? 0,
    active: json['active'] as bool? ?? true,
  );

  /// Body para crear o editar; [id] no va.
  Map<String, Object?> toJson() => {
    'name': name,
    'description': description,
    'category': category,
    'suggested_price': suggestedPrice,
    'suggested_duration_min': suggestedDurationMin,
    'active': active,
  };
}

/// Plantilla de secciones para crear un servicio.
final class SectionTemplate {
  const SectionTemplate({required this.key, required this.name, required this.sections});

  final String key;
  final String name;
  final List<Section> sections;

  factory SectionTemplate.fromJson(Map<String, Object?> json) => SectionTemplate(
    key: json['key'] as String,
    name: json['name'] as String,
    sections: [
      for (final s in json['sections'] as List<Object?>? ?? const []) Section.fromJson(s! as Map<String, Object?>),
    ],
  );
}

/// Tarjeta del catálogo como la ve el cliente.
final class CatalogCard {
  const CatalogCard({
    required this.id,
    required this.name,
    required this.shortDescription,
    required this.price,
    required this.durationMin,
    required this.category,
    required this.card,
    this.hasExtras = false,
    this.promoPrice,
    this.promoTitle = '',
  });

  final String id;
  final String name;
  final String shortDescription;

  /// El precio del servicio; con promoción va tachado y se cobra [promoPrice].
  final int price;

  /// El precio con la promoción vigente; `null` sin promoción.
  final int? promoPrice;
  final String promoTitle;

  /// Lo que se cobra hoy por el servicio, sin extras.
  int get finalPrice => promoPrice ?? price;
  final int durationMin;
  final String category;
  final ServiceCard card;

  /// Avisa que puede tener costo adicional.
  final bool hasExtras;

  factory CatalogCard.fromJson(Map<String, Object?> json) => CatalogCard(
    id: readId(json['id']),
    name: json['name'] as String,
    shortDescription: json['short_description'] as String? ?? '',
    price: json['price'] as int? ?? 0,
    durationMin: json['duration_min'] as int? ?? 0,
    category: json['category'] as String? ?? '',
    card: ServiceCard.fromJson(json['card'] as Map<String, Object?>? ?? const {}),
    hasExtras: json['has_extras'] as bool? ?? false,
    promoPrice: json['promo_price'] as int?,
    promoTitle: json['promo_title'] as String? ?? '',
  );
}

/// Un extra en el detalle, con el precio y la duración de ese servicio.
final class ExtraOption {
  const ExtraOption({
    required this.extraId,
    required this.name,
    this.description = '',
    this.price = 0,
    this.durationMin = 0,
  });

  final String extraId;
  final String name;
  final String description;
  final int price;
  final int durationMin;

  factory ExtraOption.fromJson(Map<String, Object?> json) => ExtraOption(
    extraId: readId(json['extra_id']),
    name: json['name'] as String,
    description: json['description'] as String? ?? '',
    price: json['price'] as int? ?? 0,
    durationMin: json['duration_min'] as int? ?? 0,
  );
}

/// Detalle de un servicio: lo publicado, o el borrador en la vista previa.
final class ServiceDetail {
  const ServiceDetail({
    required this.card,
    required this.sections,
    this.extras = const [],
    this.recommended = const [],
  });

  final CatalogCard card;
  final List<Section> sections;
  final List<ExtraOption> extras;
  final List<CatalogCard> recommended;

  factory ServiceDetail.fromJson(Map<String, Object?> json) => ServiceDetail(
    card: CatalogCard.fromJson(json),
    sections: [
      for (final s in json['sections'] as List<Object?>? ?? const []) Section.fromJson(s! as Map<String, Object?>),
    ],
    extras: [
      for (final e in json['extras'] as List<Object?>? ?? const []) ExtraOption.fromJson(e! as Map<String, Object?>),
    ],
    recommended: [
      for (final c in json['recommended'] as List<Object?>? ?? const [])
        CatalogCard.fromJson(c! as Map<String, Object?>),
    ],
  );
}

/// Un registro en la papelera: un soft delete que se puede recuperar.
final class TrashItem {
  const TrashItem({
    required this.id,
    required this.entity,
    required this.entityId,
    required this.name,
    required this.deletedAt,
    this.canForceDelete = false,
  });

  final String id;

  /// Tabla de donde salió, ej. `services`.
  final String entity;
  final String entityId;
  final String name;
  final DateTime deletedAt;

  /// Solo el rol admin puede borrar del todo.
  final bool canForceDelete;

  String get entityLabel => switch (entity) {
    'services' => 'Servicio',
    'extras' => 'Extra',
    'users' => 'Cuenta',
    'closures' => 'Cierre',
    'time_offs' => 'Bloqueo',
    'promotions' => 'Promoción',
    'discount_codes' => 'Código',
    'products' => 'Producto',
    'product_variants' => 'Variante',
    'suppliers' => 'Proveedor',
    'purchase_orders' => 'Orden de compra',
    'purchases' => 'Ingreso de compra',
    'internal_orders' => 'Pedido interno',
    'containers' => 'Envase',
    _ => entity,
  };

  factory TrashItem.fromJson(Map<String, Object?> json) => TrashItem(
    id: readId(json['id']),
    entity: json['entity'] as String,
    entityId: readId(json['entity_id']),
    name: json['name'] as String? ?? '',
    deletedAt: readDate(json['deleted_at']),
    canForceDelete: json['can_force_delete'] as bool? ?? false,
  );
}

/// Precio en pesos: `45000` → `$45.000`.
String formatMoney(int pesos) {
  final digits = pesos.abs().toString();
  final buffer = StringBuffer(pesos < 0 ? r'-$' : r'$');
  for (var i = 0; i < digits.length; i++) {
    if (i > 0 && (digits.length - i) % 3 == 0) buffer.write('.');
    buffer.write(digits[i]);
  }
  return buffer.toString();
}

/// Duración: `90` → `1 h 30 min`.
String formatDuration(int minutes) {
  final hours = minutes ~/ 60;
  final rest = minutes % 60;
  return switch ((hours, rest)) {
    (0, _) => '$rest min',
    (_, 0) => '$hours h',
    _ => '$hours h $rest min',
  };
}

List<String> _strings(Object? value) => (value as List<Object?>? ?? const []).cast<String>();
