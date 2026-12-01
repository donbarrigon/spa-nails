use ironforge::{Context, ForgeError, ODModel};
use mongodb::bson::{Document, doc, oid::ObjectId};
use serde::Deserialize;

use crate::app::handlers::catalog::{controllers::path_id, validators::service::collapse_spaces};
use crate::shared::{
    models::{
        extra::Extra,
        service::{Section, Service},
    },
    resources::service::{ServiceCard, ServiceDetail},
};

/// Query string de [`index`].
#[derive(Debug, Default, Deserialize)]
pub struct CatalogQuery {
    /// Texto de la barra de búsqueda.
    #[serde(default)]
    pub q: String,
    /// Chip de categoría.
    #[serde(default)]
    pub category: String,
}

impl CatalogQuery {
    /// Lee el query string del request.
    pub fn from_context(c: &Context) -> Result<Self, ForgeError> {
        match c.r.uri().query() {
            Some(raw) => {
                serde_urlencoded::from_str(raw).map_err(|_| ForgeError::bad_request().message("Invalid query"))
            }
            None => Ok(Self::default()),
        }
    }
}

/// `GET /api/catalog/services?q=&category=` — catálogo público: servicios
/// publicados y activos en el orden manual. `q` busca en nombre, descripción
/// y categoría sin distinguir mayúsculas.
pub async fn index(c: &mut Context) -> Result<(), ForgeError> {
    let query = CatalogQuery::from_context(c)?;
    let services = Service::find::<Service>(catalog_filter(&query))?.sort(doc! { "position": 1 }).get().await?;
    let cards: Vec<ServiceCard> = services.iter().filter_map(ServiceCard::from_published).collect();
    c.response_ok(&cards)
}

/// `GET /api/catalog/services/{id}` — detalle público de un servicio
/// publicado, con sus extras y recomendados.
pub async fn show(c: &mut Context) -> Result<(), ForgeError> {
    let id = path_id(c)?;
    let service = Service::find::<Service>(doc! { "_id": id, "deleted_at": null, "published.active": true })?
        .limit(1)
        .get()
        .await?
        .pop()
        .ok_or_else(|| ForgeError::not_found().message("Service not found"))?;
    let Some(content) = &service.published else {
        return Err(ForgeError::not_found().message("Service not found"));
    };

    let extra_ids: Vec<ObjectId> = content.extras.iter().map(|e| e.extra_id).collect();
    let extras = if extra_ids.is_empty() {
        Vec::new()
    } else {
        Extra::find::<Extra>(doc! { "_id": { "$in": extra_ids }, "deleted_at": null, "active": true })?.get().await?
    };

    let recommended_ids: Vec<ObjectId> = content
        .sections
        .iter()
        .flat_map(|s| match s {
            Section::Recommended { service_ids, .. } => service_ids.clone(),
            _ => Vec::new(),
        })
        .collect();
    let recommended = if recommended_ids.is_empty() {
        Vec::new()
    } else {
        let mut filter = published_filter();
        filter.insert("_id", doc! { "$in": recommended_ids });
        Service::find::<Service>(filter)?
            .sort(doc! { "position": 1 })
            .get()
            .await?
            .iter()
            .filter_map(ServiceCard::from_published)
            .collect()
    };

    let detail = ServiceDetail::from_published(&service, &extras, recommended)
        .ok_or_else(|| ForgeError::not_found().message("Service not found"))?;
    c.response_ok(&detail)
}

/// Servicios que el cliente puede ver.
pub fn published_filter() -> Document {
    doc! { "deleted_at": null, "published": { "$ne": null }, "published.active": true }
}

/// Filtro de Mongo para el catálogo con búsqueda y categoría.
pub fn catalog_filter(query: &CatalogQuery) -> Document {
    let mut filter = published_filter();

    let q: String = collapse_spaces(&query.q).chars().take(60).collect();
    if !q.is_empty() {
        let pattern = escape_regex(&q);
        filter.insert(
            "$or",
            vec![
                doc! { "published.name": { "$regex": &pattern, "$options": "i" } },
                doc! { "published.short_description": { "$regex": &pattern, "$options": "i" } },
                doc! { "published.category": { "$regex": &pattern, "$options": "i" } },
            ],
        );
    }

    let category = collapse_spaces(&query.category);
    if !category.is_empty() {
        filter.insert("published.category", category);
    }
    filter
}

/// Escapa los caracteres especiales para buscar el texto tal cual.
pub fn escape_regex(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for ch in text.chars() {
        if "\\.+*?()|[]{}^$#&-~".contains(ch) {
            out.push('\\');
        }
        out.push(ch);
    }
    out
}
