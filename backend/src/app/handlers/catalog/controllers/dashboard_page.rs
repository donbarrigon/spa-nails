//! Dashboard del catálogo: lista de servicios, editor con secciones, vista
//! previa del borrador y extras. Sin sesión lleva al login; sin el permiso
//! `catalog.manage`, al inicio. Guardar y publicar lo hace el JS contra la API.

use askama::Template;
use ironforge::{Authenticatable, Context, ForgeError, ODModel};
use mongodb::bson::{doc, oid::ObjectId};

use crate::app::{
    handlers::catalog::{
        PERMISSION_MANAGE, PERMISSION_PUBLISH,
        controllers::{
            catalog_page::{ServicePage, detail},
            path_id,
        },
        templates,
        views::{BACKGROUNDS, background_key, section_kind},
    },
    ui::{Section, Shell, duration, money, redirect, render},
};
use crate::shared::{
    models::{
        extra::Extra,
        service::{Background, Badge, Section as ServiceSection, Service, ServiceContent},
    },
    resources::session_user::SessionUser,
};

// === Lista ======================================================

#[derive(Template)]
#[template(path = "pages/dashboard/catalog_page.html")]
struct CatalogPage {
    shell: Shell,
    rows: Vec<ServiceRow>,
    templates: Vec<(&'static str, &'static str)>,
}

pub struct ServiceRow {
    pub id: String,
    pub name: String,
    pub category: String,
    pub price: String,
    pub duration: String,
    pub status: &'static str,
    /// Tono del `status_chip`.
    pub tone: &'static str,
}

impl ServiceRow {
    fn new(service: &Service) -> Option<Self> {
        let draft = &service.draft;
        let (status, tone) = match (&service.published, service.has_unpublished_changes()) {
            (None, _) => ("Sin publicar", "neutral"),
            (Some(p), _) if !p.active => ("Oculto", "neutral"),
            (Some(_), true) => ("Cambios sin publicar", "warning"),
            (Some(_), false) => ("Publicado", "success"),
        };
        Some(Self {
            id: service.id?.to_hex(),
            name: draft.name.clone(),
            category: draft.category.clone(),
            price: money(draft.price),
            duration: duration(draft.duration_min),
            status,
            tone,
        })
    }
}

/// `GET /dashboard/catalog`
pub async fn catalog_page(c: &mut Context) -> Result<(), ForgeError> {
    let Some((shell, _)) = page_shell(c, "Catálogo").await? else {
        return Ok(());
    };
    let services = Service::find::<Service>(doc! { "deleted_at": null })?.sort(doc! { "position": 1 }).get().await?;
    let rows = services.iter().filter_map(ServiceRow::new).collect();
    let templates = templates::all().into_iter().map(|t| (t.key, t.name)).collect();
    render(c, &CatalogPage { shell, rows, templates })
}

// === Editor =====================================================

#[derive(Template)]
#[template(path = "pages/dashboard/service_editor_page.html")]
struct ServiceEditorPage {
    shell: Shell,
    editor: EditorView,
    can_publish: bool,
}

pub struct EditorView {
    /// Vacío al crear.
    pub id: String,
    pub name: String,
    pub short_description: String,
    pub price: String,
    pub duration_min: String,
    pub category: String,
    pub background: &'static str,
    /// `new`, `popular` o vacío.
    pub badge: &'static str,
    pub featured: bool,
    pub active: bool,
    pub published: bool,
    pub has_unpublished_changes: bool,
    pub extras: Vec<ExtraRow>,
    pub sections: Vec<SectionEditor>,
    /// Una sección vacía de cada tipo, para el botón "Agregar sección".
    pub blank_sections: Vec<SectionEditor>,
    /// Otros servicios, para las secciones de recomendados: `(id, nombre)`.
    pub services: Vec<(String, String)>,
    /// Categorías que ya existen, para sugerirlas.
    pub categories: Vec<String>,
    pub backgrounds: &'static [(Background, &'static str, &'static str)],
}

/// Un extra del catálogo en el editor: si el servicio lo ofrece y a qué
/// precio y duración. Si no lo ofrece, se precargan los sugeridos.
pub struct ExtraRow {
    pub id: String,
    pub name: String,
    pub included: bool,
    pub active: bool,
    pub price: i64,
    pub duration_min: u32,
    /// El extra está desactivado en el catálogo.
    pub disabled_in_catalog: bool,
}

/// Una sección en el editor. Las listas van una por línea.
pub struct SectionEditor {
    pub kind: &'static str,
    pub label: &'static str,
    pub title: String,
    /// Pasos, incluye, advertencias: uno por línea.
    pub lines: String,
    /// "No incluye": uno por línea.
    pub other_lines: String,
    /// Cuidados y texto libre.
    pub text: String,
    pub lasts_days: String,
    pub touch_up_days: String,
    /// Preguntas: pregunta en la primera línea, respuesta debajo, y una línea
    /// en blanco entre preguntas.
    pub faq: String,
    pub service_ids: Vec<String>,
}

impl SectionEditor {
    fn new(section: &ServiceSection) -> Self {
        let kind = section_kind(section);
        let mut view = Self {
            kind,
            label: section_label(kind),
            title: String::new(),
            lines: String::new(),
            other_lines: String::new(),
            text: String::new(),
            lasts_days: String::new(),
            touch_up_days: String::new(),
            faq: String::new(),
            service_ids: Vec::new(),
        };
        match section {
            ServiceSection::Process { title, steps } => {
                view.title = title.clone();
                view.lines = steps.join("\n");
            }
            ServiceSection::Extras { title } => view.title = title.clone(),
            ServiceSection::Recommended { title, service_ids } => {
                view.title = title.clone();
                view.service_ids = service_ids.iter().map(|id| id.to_hex()).collect();
            }
            ServiceSection::Includes { included, excluded } => {
                view.lines = included.join("\n");
                view.other_lines = excluded.join("\n");
            }
            ServiceSection::Aftercare { text, lasts_days, touch_up_days } => {
                view.text = text.clone();
                view.lasts_days = lasts_days.map(|d| d.to_string()).unwrap_or_default();
                view.touch_up_days = touch_up_days.map(|d| d.to_string()).unwrap_or_default();
            }
            ServiceSection::Warnings { items } => view.lines = items.join("\n"),
            ServiceSection::Faq { items } => {
                view.faq =
                    items.iter().map(|i| format!("{}\n{}", i.question, i.answer)).collect::<Vec<_>>().join("\n\n");
            }
            ServiceSection::Gallery { .. } => {}
            ServiceSection::Text { title, body } => {
                view.title = title.clone().unwrap_or_default();
                view.text = body.clone();
            }
        }
        view
    }

    pub fn selects(&self, id: &str) -> bool {
        self.service_ids.iter().any(|s| s == id)
    }
}

fn section_label(kind: &str) -> &'static str {
    match kind {
        "process" => "Proceso",
        "extras" => "Extras",
        "recommended" => "Recomendados",
        "includes" => "Incluye / no incluye",
        "aftercare" => "Cuidados",
        "warnings" => "Advertencias",
        "faq" => "Preguntas frecuentes",
        "gallery" => "Galería",
        _ => "Texto libre",
    }
}

/// Secciones que se pueden agregar desde el editor. La galería espera la
/// subida de imágenes.
fn blank_sections() -> Vec<SectionEditor> {
    [
        ServiceSection::Process { title: "Así lo hacemos".into(), steps: Vec::new() },
        ServiceSection::Extras { title: "Agrégale".into() },
        ServiceSection::Recommended { title: "También te puede gustar".into(), service_ids: Vec::new() },
        ServiceSection::Includes { included: Vec::new(), excluded: Vec::new() },
        ServiceSection::Aftercare { text: String::new(), lasts_days: None, touch_up_days: None },
        ServiceSection::Warnings { items: Vec::new() },
        ServiceSection::Faq { items: Vec::new() },
        ServiceSection::Text { title: None, body: String::new() },
    ]
    .iter()
    .map(SectionEditor::new)
    .collect()
}

/// `GET /dashboard/catalog/services/new?template=basic`
pub async fn new_service_page(c: &mut Context) -> Result<(), ForgeError> {
    let Some((shell, can_publish)) = page_shell(c, "Nuevo servicio").await? else {
        return Ok(());
    };
    let key =
        c.r.uri()
            .query()
            .and_then(|q| serde_urlencoded::from_str::<Vec<(String, String)>>(q).ok())
            .and_then(|pairs| pairs.into_iter().find(|(k, _)| k == "template").map(|(_, v)| v))
            .unwrap_or_default();
    let sections = templates::all().into_iter().find(|t| t.key == key).map(|t| t.sections).unwrap_or_default();

    let mut editor = editor(None, None, &sections).await?;
    editor.active = true;
    render(c, &ServiceEditorPage { shell, editor, can_publish })
}

/// `GET /dashboard/catalog/services/{id}`
pub async fn edit_service_page(c: &mut Context) -> Result<(), ForgeError> {
    let Some((shell, can_publish)) = page_shell(c, "Editar servicio").await? else {
        return Ok(());
    };
    let service = find_service(path_id(c)?).await?;
    let editor = editor(Some(&service), Some(&service.draft), &service.draft.sections).await?;
    render(c, &ServiceEditorPage { shell, editor, can_publish })
}

/// `GET /dashboard/catalog/services/{id}/preview` — el borrador con la misma
/// plantilla que la página pública.
pub async fn preview_service_page(c: &mut Context) -> Result<(), ForgeError> {
    let Some((mut shell, _)) = page_shell(c, "Vista previa").await? else {
        return Ok(());
    };
    let service = find_service(path_id(c)?).await?;
    let id = service.id.ok_or_else(ForgeError::not_found)?;
    let detail = detail(id, &service.draft).await?;
    shell.title = format!("Vista previa: {}", service.draft.name);
    let back_href = format!("/dashboard/catalog/services/{}", id.to_hex());
    render(c, &ServicePage { shell, detail, back_href, preview: true })
}

async fn editor(
    service: Option<&Service>,
    content: Option<&ServiceContent>,
    sections: &[ServiceSection],
) -> Result<EditorView, ForgeError> {
    let this = service.and_then(|s| s.id);

    let catalog_extras = Extra::find::<Extra>(doc! { "deleted_at": null })?.sort(doc! { "name": 1 }).get().await?;
    let extras = catalog_extras
        .iter()
        .filter_map(|extra| {
            let id = extra.id?;
            let offered = content.and_then(|c| c.extras.iter().find(|e| e.extra_id == id));
            Some(ExtraRow {
                id: id.to_hex(),
                name: extra.name.clone(),
                included: offered.is_some(),
                active: offered.is_none_or(|e| e.active),
                price: offered.map_or(extra.suggested_price, |e| e.price),
                duration_min: offered.map_or(extra.suggested_duration_min, |e| e.duration_min),
                disabled_in_catalog: !extra.active,
            })
        })
        .collect();

    let others = Service::find::<Service>(doc! { "deleted_at": null })?.sort(doc! { "position": 1 }).get().await?;
    let mut categories: Vec<String> = others.iter().map(|s| s.draft.category.clone()).collect();
    categories.sort();
    categories.dedup();
    let services =
        others.iter().filter(|s| s.id != this).filter_map(|s| Some((s.id?.to_hex(), s.draft.name.clone()))).collect();

    Ok(EditorView {
        id: this.map(|id| id.to_hex()).unwrap_or_default(),
        name: content.map(|c| c.name.clone()).unwrap_or_default(),
        short_description: content.map(|c| c.short_description.clone()).unwrap_or_default(),
        price: content.map(|c| c.price.to_string()).unwrap_or_default(),
        duration_min: content.map(|c| c.duration_min.to_string()).unwrap_or_default(),
        category: content.map(|c| c.category.clone()).unwrap_or_default(),
        background: content.map_or("rose", |c| background_key(c.card.background)),
        badge: match content.and_then(|c| c.card.badge) {
            Some(Badge::New) => "new",
            Some(Badge::Popular) => "popular",
            None => "",
        },
        featured: content.is_some_and(|c| c.card.featured),
        active: content.is_none_or(|c| c.active),
        published: service.is_some_and(|s| s.published.is_some()),
        has_unpublished_changes: service.is_some_and(Service::has_unpublished_changes),
        extras,
        sections: sections
            .iter()
            .filter(|s| !matches!(s, ServiceSection::Gallery { .. }))
            .map(SectionEditor::new)
            .collect(),
        blank_sections: blank_sections(),
        services,
        categories,
        backgrounds: &BACKGROUNDS,
    })
}

// === Extras =====================================================

#[derive(Template)]
#[template(path = "pages/dashboard/extras_page.html")]
struct ExtrasPage {
    shell: Shell,
    extras: Vec<ExtraListRow>,
}

pub struct ExtraListRow {
    pub id: String,
    pub name: String,
    pub description: String,
    pub category: String,
    pub suggested_price: i64,
    pub suggested_duration_min: u32,
    pub price: String,
    pub duration: String,
    pub active: bool,
}

/// `GET /dashboard/catalog/extras`
pub async fn extras_page(c: &mut Context) -> Result<(), ForgeError> {
    let Some((shell, _)) = page_shell(c, "Extras").await? else {
        return Ok(());
    };
    let extras = Extra::find::<Extra>(doc! { "deleted_at": null })?
        .sort(doc! { "name": 1 })
        .get()
        .await?
        .into_iter()
        .filter_map(|e| {
            Some(ExtraListRow {
                id: e.id?.to_hex(),
                price: money(e.suggested_price),
                duration: duration(e.suggested_duration_min),
                name: e.name,
                description: e.description,
                category: e.category,
                suggested_price: e.suggested_price,
                suggested_duration_min: e.suggested_duration_min,
                active: e.active,
            })
        })
        .collect();
    render(c, &ExtrasPage { shell, extras })
}

// === Ayudas =====================================================

/// Shell del dashboard y si puede publicar. `None` si ya respondió el
/// redirect (sin sesión o sin permiso).
async fn page_shell(c: &mut Context, title: &'static str) -> Result<Option<(Shell, bool)>, ForgeError> {
    let Some(auth) = c.try_auth::<SessionUser>().await? else {
        redirect(c, "/login")?;
        return Ok(None);
    };
    if !auth.user.has_permission(PERMISSION_MANAGE) {
        redirect(c, "/")?;
        return Ok(None);
    }
    let can_publish = auth.user.has_permission(PERMISSION_PUBLISH);
    let shell = Shell::new(c, title, Section::Catalog, Some(&auth.user))?;
    Ok(Some((shell, can_publish)))
}

async fn find_service(id: ObjectId) -> Result<Service, ForgeError> {
    Service::find::<Service>(doc! { "_id": id, "deleted_at": null })?
        .limit(1)
        .get()
        .await?
        .pop()
        .ok_or_else(|| ForgeError::not_found().message("Service not found"))
}
