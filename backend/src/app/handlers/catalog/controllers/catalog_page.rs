//! Páginas públicas del catálogo: la lista con búsqueda y el detalle.

use askama::Template;
use ironforge::{Context, ForgeError, ODModel};
use mongodb::bson::{doc, oid::ObjectId};

use crate::app::{
    handlers::catalog::{
        controllers::{
            catalog::{CatalogQuery, catalog_filter, published_filter},
            path_id,
        },
        views::{CardView, DetailView},
    },
    ui::{Section, Shell, render},
};
use crate::shared::{
    models::{
        extra::Extra,
        service::{self, Service, ServiceContent},
    },
    resources::session_user::SessionUser,
};

#[derive(Template)]
#[template(path = "pages/catalog/services_page.html")]
struct ServicesPage {
    shell: Shell,
    cards: Vec<CardView>,
    categories: Vec<String>,
    q: String,
    category: String,
}

#[derive(Template)]
#[template(path = "pages/catalog/service_page.html")]
pub struct ServicePage {
    pub shell: Shell,
    pub detail: DetailView,
    /// Enlace del botón de volver.
    pub back_href: String,
    /// Vista previa del borrador en el dashboard: muestra el aviso.
    pub preview: bool,
}

/// `GET /services?q=&category=` — catálogo con la barra de búsqueda y los
/// chips de categoría. La búsqueda es un formulario `GET`: no necesita JS.
pub async fn services_page(c: &mut Context) -> Result<(), ForgeError> {
    let user = c.try_auth::<SessionUser>().await?;
    let query = CatalogQuery::from_context(c)?;

    let services = Service::find::<Service>(catalog_filter(&query))?.sort(doc! { "position": 1 }).get().await?;
    let cards = services.iter().filter_map(CardView::published).collect();

    // Las categorías salen de todo lo publicado, no solo de lo filtrado.
    let mut categories: Vec<String> = Service::find::<Service>(published_filter())?
        .get()
        .await?
        .into_iter()
        .filter_map(|s| s.published.map(|p| p.category))
        .collect();
    categories.sort();
    categories.dedup();

    let shell = Shell::new(c, "Servicios", Section::Services, user.as_ref().map(|a| &*a.user))?;
    render(c, &ServicesPage { shell, cards, categories, q: query.q, category: query.category })
}

/// `GET /services/{id}` — detalle de un servicio publicado.
pub async fn service_page(c: &mut Context) -> Result<(), ForgeError> {
    let user = c.try_auth::<SessionUser>().await?;
    let id = path_id(c)?;
    let mut filter = published_filter();
    filter.insert("_id", id);
    let service = Service::find::<Service>(filter)?
        .limit(1)
        .get()
        .await?
        .pop()
        .ok_or_else(|| ForgeError::not_found().message("Service not found"))?;
    let content = service.published.as_ref().ok_or_else(ForgeError::not_found)?;

    let detail = detail(id, content).await?;
    let shell = Shell::new(c, content.name.clone(), Section::Services, user.as_ref().map(|a| &*a.user))?;
    render(c, &ServicePage { shell, detail, back_href: "/services".into(), preview: false })
}

/// Carga los extras y los recomendados del contenido y arma el detalle.
pub async fn detail(id: ObjectId, content: &ServiceContent) -> Result<DetailView, ForgeError> {
    let extra_ids: Vec<_> = content.extras.iter().map(|e| e.extra_id).collect();
    let extras = if extra_ids.is_empty() {
        Vec::new()
    } else {
        Extra::find::<Extra>(doc! { "_id": { "$in": extra_ids } })?.get().await?
    };

    let recommended_ids: Vec<_> = content
        .sections
        .iter()
        .flat_map(|s| match s {
            service::Section::Recommended { service_ids, .. } => service_ids.clone(),
            _ => Vec::new(),
        })
        .collect();
    let recommended = if recommended_ids.is_empty() {
        Vec::new()
    } else {
        let mut filter = published_filter();
        filter.insert("_id", doc! { "$in": recommended_ids });
        Service::find::<Service>(filter)?.get().await?
    };

    Ok(DetailView::new(id, content, &extras, &recommended))
}
