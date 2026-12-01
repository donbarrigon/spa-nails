use std::collections::HashSet;

use ironforge::{Context, StrFormat, ValidationError, Validator};
use ironforge_macros::rules;
use mongodb::bson::oid::ObjectId;
use serde::{Deserialize, Serialize};

use crate::app::handlers::catalog::validators::extra::{MAX_DURATION_MIN, MAX_PRICE};
use crate::shared::models::service::{Background, Badge, Card, FaqItem, Section, ServiceContent, ServiceExtra};

const MAX_SECTIONS: usize = 15;
const MAX_EXTRAS: usize = 30;
const MAX_ITEMS: usize = 20;
const MAX_RECOMMENDED: usize = 6;

/// Borrador de un servicio: campos fijos, extras y secciones. La imagen de
/// la tarjeta no viene aquí; se sube aparte.
#[derive(Serialize, Deserialize)]
pub struct ServiceValidator {
    pub name: String,
    pub short_description: String,
    pub price: i64,
    pub duration_min: u32,
    pub category: String,
    pub background: Background,
    #[serde(default)]
    pub badge: Option<Badge>,
    #[serde(default)]
    pub featured: bool,
    #[serde(default)]
    pub extras: Vec<ServiceExtra>,
    #[serde(default)]
    pub sections: Vec<Section>,
    #[serde(default = "default_true")]
    pub active: bool,
}

fn default_true() -> bool {
    true
}

impl Validator for ServiceValidator {
    fn prepare_for_validation(&mut self, _: &mut Context) -> Result<(), ValidationError> {
        self.name = collapse_spaces(&self.name);
        self.short_description = collapse_spaces(&self.short_description);
        self.category = collapse_spaces(&self.category).to_title_case_es();
        for section in &mut self.sections {
            trim_section(section);
        }
        Ok(())
    }

    fn validate(&mut self, c: &mut Context) -> Result<(), ValidationError> {
        let mut err = match rules! {
            self, c,
            name => [ required(), min(3), max(60) ],
            short_description => [ required(), max(160) ],
            price => [ between(0, MAX_PRICE) ],
            duration_min => [ between(5, MAX_DURATION_MIN) ],
            category => [ required(), max(40) ],
        } {
            Ok(()) => ValidationError::new(),
            Err(e) => e,
        };
        for (field, message) in self.issues() {
            err.push(field.clone(), message.to_string(), vec![("field", field)]);
        }
        if err.has_errors() { Err(err) } else { Ok(()) }
    }
}

impl ServiceValidator {
    /// IDs de extras y servicios recomendados, para que el controller
    /// revise que existan.
    pub fn extra_ids(&self) -> Vec<ObjectId> {
        self.extras.iter().map(|e| e.extra_id).collect()
    }

    pub fn recommended_ids(&self) -> Vec<ObjectId> {
        let mut ids: Vec<ObjectId> = self
            .sections
            .iter()
            .flat_map(|s| match s {
                Section::Recommended { service_ids, .. } => service_ids.clone(),
                _ => Vec::new(),
            })
            .collect();
        ids.sort();
        ids.dedup();
        ids
    }

    /// Contenido del borrador; `image` es la que ya tenía el servicio.
    pub fn into_content(self, image: Option<String>) -> ServiceContent {
        ServiceContent {
            name: self.name,
            short_description: self.short_description,
            price: self.price,
            duration_min: self.duration_min,
            category: self.category,
            card: Card { image, background: self.background, badge: self.badge, featured: self.featured },
            extras: self.extras,
            sections: self.sections,
            active: self.active,
        }
    }

    /// Errores de extras y secciones como `(campo, mensaje)`. El campo lleva
    /// la ruta, ej. `sections.2.steps.0`.
    fn issues(&self) -> Vec<(String, &'static str)> {
        let mut out = Vec::new();

        if self.extras.len() > MAX_EXTRAS {
            out.push(("extras".into(), "the :field field has too many items"));
        }
        let mut seen = HashSet::new();
        for (i, extra) in self.extras.iter().enumerate() {
            if !seen.insert(extra.extra_id) {
                out.push((format!("extras.{i}.extra_id"), "the :field field is repeated"));
            }
            if !(0..=MAX_PRICE).contains(&extra.price) {
                out.push((format!("extras.{i}.price"), "the :field field must be a valid price"));
            }
            if extra.duration_min > MAX_DURATION_MIN {
                out.push((format!("extras.{i}.duration_min"), "the :field field is too long"));
            }
        }

        if self.sections.len() > MAX_SECTIONS {
            out.push(("sections".into(), "the :field field has too many items"));
        }
        let has_extras_section = self.sections.iter().any(|s| matches!(s, Section::Extras { .. }));
        if has_extras_section && self.extras.is_empty() {
            out.push(("extras".into(), "add at least one extra or remove the extras section"));
        }
        for (i, section) in self.sections.iter().enumerate() {
            section_issues(&format!("sections.{i}"), section, &mut out);
        }
        out
    }
}

/// Errores de una sección; `at` es su ruta (`sections.2`).
fn section_issues(at: &str, section: &Section, out: &mut Vec<(String, &'static str)>) {
    let mut check = |ok: bool, field: &str, message: &'static str| {
        if !ok {
            out.push((format!("{at}.{field}"), message));
        }
    };
    let title_ok = |t: &str| (1..=60).contains(&t.chars().count());
    const TITLE: &str = "the :field field is required and must be at most 60 characters";
    const LIST: &str = "the :field field must have between 1 and 20 items";
    const ITEM: &str = "each item must have between 1 and 200 characters";

    match section {
        Section::Process { title, steps } => {
            check(title_ok(title), "title", TITLE);
            check(list_ok(steps, 1, MAX_ITEMS), "steps", LIST);
            check(items_ok(steps, 200), "steps", ITEM);
        }
        Section::Extras { title } => check(title_ok(title), "title", TITLE),
        Section::Recommended { title, service_ids } => {
            check(title_ok(title), "title", TITLE);
            let unique: HashSet<_> = service_ids.iter().collect();
            check(
                (1..=MAX_RECOMMENDED).contains(&service_ids.len()) && unique.len() == service_ids.len(),
                "service_ids",
                "choose between 1 and 6 different services",
            );
        }
        Section::Includes { included, excluded } => {
            check(
                !(included.is_empty() && excluded.is_empty())
                    && included.len() <= MAX_ITEMS
                    && excluded.len() <= MAX_ITEMS,
                "included",
                "add between 1 and 20 items to at least one list",
            );
            check(items_ok(included, 120) && items_ok(excluded, 120), "included", ITEM);
        }
        Section::Aftercare { text, lasts_days, touch_up_days } => {
            check(
                (1..=1000).contains(&text.chars().count()),
                "text",
                "the :field field is required and must be at most 1000 characters",
            );
            check(
                lasts_days.is_none_or(|d| (1..=365).contains(&d)),
                "lasts_days",
                "the :field field must be between 1 and 365",
            );
            check(
                touch_up_days.is_none_or(|d| (1..=365).contains(&d)),
                "touch_up_days",
                "the :field field must be between 1 and 365",
            );
        }
        Section::Warnings { items } => {
            check(list_ok(items, 1, MAX_ITEMS), "items", LIST);
            check(items_ok(items, 200), "items", ITEM);
        }
        Section::Faq { items } => {
            check(list_ok(items, 1, MAX_ITEMS), "items", LIST);
            check(
                items.iter().all(|FaqItem { question, answer }| {
                    (1..=150).contains(&question.chars().count()) && (1..=1000).contains(&answer.chars().count())
                }),
                "items",
                "each question needs up to 150 characters and an answer of up to 1000",
            );
        }
        // Las imágenes de la galería esperan la subida de archivos del catálogo.
        Section::Gallery { .. } => check(false, "images", "the gallery is not available yet"),
        Section::Text { title, body } => {
            check(title.as_deref().is_none_or(title_ok), "title", TITLE);
            check(
                (1..=3000).contains(&body.chars().count()),
                "body",
                "the :field field is required and must be at most 3000 characters",
            );
        }
    }
}

fn list_ok<T>(list: &[T], min: usize, max: usize) -> bool {
    (min..=max).contains(&list.len())
}

fn items_ok(items: &[String], max_chars: usize) -> bool {
    items.iter().all(|i| (1..=max_chars).contains(&i.chars().count()))
}

/// Quita espacios sobrantes de los textos de la sección.
fn trim_section(section: &mut Section) {
    let trim_all = |items: &mut Vec<String>| {
        for item in items.iter_mut() {
            *item = collapse_spaces(item);
        }
    };
    match section {
        Section::Process { title, steps } => {
            *title = collapse_spaces(title);
            trim_all(steps);
        }
        Section::Extras { title } | Section::Recommended { title, .. } => *title = collapse_spaces(title),
        Section::Includes { included, excluded } => {
            trim_all(included);
            trim_all(excluded);
        }
        Section::Aftercare { text, .. } => *text = text.trim().to_string(),
        Section::Warnings { items } => trim_all(items),
        Section::Faq { items } => {
            for item in items {
                item.question = collapse_spaces(&item.question);
                item.answer = item.answer.trim().to_string();
            }
        }
        Section::Gallery { .. } => {}
        Section::Text { title, body } => {
            *title = title.as_deref().map(collapse_spaces).filter(|t| !t.is_empty());
            *body = body.trim().to_string();
        }
    }
}

pub fn collapse_spaces(value: &str) -> String {
    value.split_whitespace().collect::<Vec<_>>().join(" ")
}

#[cfg(test)]
mod tests {
    use super::*;

    fn issues(section: Section) -> Vec<String> {
        let mut out = Vec::new();
        section_issues("sections.0", &section, &mut out);
        out.into_iter().map(|(f, _)| f).collect()
    }

    #[test]
    fn proceso_necesita_titulo_y_pasos() {
        assert!(issues(Section::Process { title: "Así".into(), steps: vec!["Limado".into()] }).is_empty());
        assert_eq!(
            issues(Section::Process { title: "".into(), steps: vec![] }),
            vec!["sections.0.title", "sections.0.steps"]
        );
        assert_eq!(issues(Section::Process { title: "Así".into(), steps: vec!["".into()] }), vec!["sections.0.steps"]);
    }

    #[test]
    fn recomendados_entre_uno_y_seis_sin_repetir() {
        let id = ObjectId::new();
        let ok = Section::Recommended { title: "Mira".into(), service_ids: vec![id] };
        assert!(issues(ok).is_empty());
        let repeated = Section::Recommended { title: "Mira".into(), service_ids: vec![id, id] };
        assert_eq!(issues(repeated), vec!["sections.0.service_ids"]);
        let empty = Section::Recommended { title: "Mira".into(), service_ids: vec![] };
        assert_eq!(issues(empty), vec!["sections.0.service_ids"]);
    }

    #[test]
    fn incluye_necesita_al_menos_una_lista() {
        assert_eq!(issues(Section::Includes { included: vec![], excluded: vec![] }), vec!["sections.0.included"]);
        assert!(issues(Section::Includes { included: vec![], excluded: vec!["Retiro".into()] }).is_empty());
    }

    #[test]
    fn cuidados_con_dias_opcionales_en_rango() {
        let ok =
            Section::Aftercare { text: "Evita el agua caliente".into(), lasts_days: Some(21), touch_up_days: None };
        assert!(issues(ok).is_empty());
        let bad = Section::Aftercare { text: "".into(), lasts_days: Some(0), touch_up_days: Some(400) };
        assert_eq!(issues(bad), vec!["sections.0.text", "sections.0.lasts_days", "sections.0.touch_up_days"]);
    }

    #[test]
    fn galeria_aun_no_disponible() {
        assert_eq!(issues(Section::Gallery { images: vec![] }), vec!["sections.0.images"]);
    }

    #[test]
    fn texto_libre_con_titulo_opcional() {
        assert!(issues(Section::Text { title: None, body: "Hola".into() }).is_empty());
        assert_eq!(issues(Section::Text { title: None, body: "".into() }), vec!["sections.0.body"]);
    }

    #[test]
    fn trim_section_limpia_espacios_y_titulo_vacio() {
        let mut s = Section::Text { title: Some("   ".into()), body: "  hola  ".into() };
        trim_section(&mut s);
        assert_eq!(s, Section::Text { title: None, body: "hola".into() });
    }
}
