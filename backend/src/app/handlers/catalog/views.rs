//! Datos del catálogo ya preparados para las plantillas. El detalle público
//! y la vista previa del dashboard usan [`DetailView`], así se ven igual.

use mongodb::bson::oid::ObjectId;

use crate::app::ui::{duration, money};
use crate::shared::models::{
    extra::Extra,
    service::{Background, Badge, Section, Service, ServiceContent},
};

/// Fondos de la paleta: clave (clase CSS y valor de la API) y nombre.
pub const BACKGROUNDS: [(Background, &str, &str); 5] = [
    (Background::Rose, "rose", "Rosa"),
    (Background::Nude, "nude", "Nude"),
    (Background::Lilac, "lilac", "Lila"),
    (Background::Mint, "mint", "Menta"),
    (Background::Gold, "gold", "Dorado"),
];

pub fn background_key(background: Background) -> &'static str {
    BACKGROUNDS.iter().find(|(b, _, _)| *b == background).map_or("rose", |(_, key, _)| key)
}

pub fn badge_label(badge: Badge) -> &'static str {
    match badge {
        Badge::New => "Nuevo",
        Badge::Popular => "Popular",
    }
}

// === Tarjeta ====================================================

/// Tarjeta del catálogo.
pub struct CardView {
    pub id: String,
    pub name: String,
    pub short_description: String,
    pub price: String,
    pub duration: String,
    pub category: String,
    /// Clase del fondo (`rose`, `nude`...).
    pub background: &'static str,
    pub image_url: String,
    pub badge: Option<&'static str>,
    pub featured: bool,
    pub has_extras: bool,
}

impl CardView {
    pub fn new(id: ObjectId, content: &ServiceContent) -> Self {
        let card = &content.card;
        Self {
            id: id.to_hex(),
            name: content.name.clone(),
            short_description: content.short_description.clone(),
            price: money(content.price),
            duration: duration(content.duration_min),
            category: content.category.clone(),
            background: background_key(card.background),
            image_url: card.image.as_deref().map(|p| format!("/storage/{p}")).unwrap_or_default(),
            badge: card.badge.map(badge_label),
            featured: card.featured,
            has_extras: content.extras.iter().any(|e| e.active),
        }
    }

    /// Tarjeta de lo publicado; `None` si no está publicado.
    pub fn published(service: &Service) -> Option<Self> {
        Some(Self::new(service.id?, service.published.as_ref()?))
    }
}

// === Detalle ====================================================

pub struct DetailView {
    pub card: CardView,
    pub sections: Vec<SectionView>,
}

/// Una sección lista para pintar. `kind` es el `type` de la sección.
pub struct SectionView {
    pub kind: &'static str,
    pub title: String,
    pub items: Vec<String>,
    /// "No incluye" en la sección de incluye.
    pub other_items: Vec<String>,
    /// Párrafos de cuidados o del texto libre.
    pub paragraphs: Vec<String>,
    pub facts: Vec<String>,
    pub faq: Vec<(String, String)>,
    pub extras: Vec<ExtraView>,
    pub cards: Vec<CardView>,
}

pub struct ExtraView {
    pub name: String,
    pub description: String,
    pub price: String,
    pub duration: String,
}

impl DetailView {
    /// `extras` son los del catálogo (los borrados o inactivos no se muestran);
    /// `recommended` son los servicios publicados que se pueden recomendar.
    pub fn new(id: ObjectId, content: &ServiceContent, extras: &[Extra], recommended: &[Service]) -> Self {
        let extra_views: Vec<ExtraView> = content
            .extras
            .iter()
            .filter(|e| e.active)
            .filter_map(|e| {
                let extra = extras.iter().find(|x| x.id == Some(e.extra_id) && x.active && x.deleted_at.is_none())?;
                Some(ExtraView {
                    name: extra.name.clone(),
                    description: extra.description.clone(),
                    price: money(e.price),
                    duration: format!("+{}", duration(e.duration_min)),
                })
            })
            .collect();

        let mut card = CardView::new(id, content);
        card.has_extras = !extra_views.is_empty();
        let mut extra_views = Some(extra_views);

        let sections = content
            .sections
            .iter()
            .filter_map(|section| {
                let mut view = SectionView::empty(section_kind(section));
                match section {
                    Section::Process { title, steps } => {
                        view.title = title.clone();
                        view.items = steps.clone();
                    }
                    Section::Extras { title } => {
                        view.title = title.clone();
                        // Solo la primera sección de extras los muestra.
                        view.extras = extra_views.take()?;
                        if view.extras.is_empty() {
                            return None;
                        }
                    }
                    Section::Recommended { title, service_ids } => {
                        view.title = title.clone();
                        view.cards = service_ids
                            .iter()
                            .filter_map(|id| recommended.iter().find(|s| s.id == Some(*id)))
                            .filter_map(CardView::published)
                            .collect();
                        if view.cards.is_empty() {
                            return None;
                        }
                    }
                    Section::Includes { included, excluded } => {
                        view.title = "Qué incluye".into();
                        view.items = included.clone();
                        view.other_items = excluded.clone();
                    }
                    Section::Aftercare { text, lasts_days, touch_up_days } => {
                        view.title = "Cuidados".into();
                        view.paragraphs = paragraphs(text);
                        if let Some(d) = lasts_days {
                            view.facts.push(format!("Dura hasta {d} días"));
                        }
                        if let Some(d) = touch_up_days {
                            view.facts.push(format!("Retoque cada {d} días"));
                        }
                    }
                    Section::Warnings { items } => {
                        view.title = "Antes de reservar".into();
                        view.items = items.clone();
                    }
                    Section::Faq { items } => {
                        view.title = "Preguntas frecuentes".into();
                        view.faq = items.iter().map(|i| (i.question.clone(), i.answer.clone())).collect();
                    }
                    Section::Gallery { .. } => return None,
                    Section::Text { title, body } => {
                        view.title = title.clone().unwrap_or_default();
                        view.paragraphs = paragraphs(body);
                    }
                }
                Some(view)
            })
            .collect();

        Self { card, sections }
    }
}

impl SectionView {
    fn empty(kind: &'static str) -> Self {
        Self {
            kind,
            title: String::new(),
            items: Vec::new(),
            other_items: Vec::new(),
            paragraphs: Vec::new(),
            facts: Vec::new(),
            faq: Vec::new(),
            extras: Vec::new(),
            cards: Vec::new(),
        }
    }
}

/// El `type` con que se guarda la sección.
pub fn section_kind(section: &Section) -> &'static str {
    match section {
        Section::Process { .. } => "process",
        Section::Extras { .. } => "extras",
        Section::Recommended { .. } => "recommended",
        Section::Includes { .. } => "includes",
        Section::Aftercare { .. } => "aftercare",
        Section::Warnings { .. } => "warnings",
        Section::Faq { .. } => "faq",
        Section::Gallery { .. } => "gallery",
        Section::Text { .. } => "text",
    }
}

/// Texto en párrafos, separados por una línea en blanco.
pub fn paragraphs(text: &str) -> Vec<String> {
    text.split("\n\n").map(|p| p.split_whitespace().collect::<Vec<_>>().join(" ")).filter(|p| !p.is_empty()).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parrafos_por_linea_en_blanco() {
        assert_eq!(paragraphs("Uno\ncon salto\n\n\nDos  "), vec!["Uno con salto", "Dos"]);
        assert!(paragraphs("  \n\n ").is_empty());
    }
}
