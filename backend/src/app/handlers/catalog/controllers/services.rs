use ironforge::db::history_model::{
    ActionType::{Create, Delete, Update},
    History,
};
use ironforge::{Context, ForgeError, ODModel, ValidationError, Validator};
use ironforge_macros::rules;
use mongodb::bson::{DateTime, doc, oid::ObjectId};
use serde::{Deserialize, Serialize};
use serde_json::json;

use crate::app::handlers::catalog::{
    PERMISSION_MANAGE, PERMISSION_PUBLISH, controllers::path_id, policies::catalog::catalog_policy, templates,
    validators::service::ServiceValidator,
};
use crate::shared::resources::session_user::SessionUser;
use crate::shared::{
    models::{extra::Extra, service::Service},
    resources::service::ServiceAdmin,
};

/// `GET /api/admin/catalog/templates` — plantillas de secciones para crear
/// un servicio. Exige `catalog.manage`.
pub async fn templates(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    c.response_ok(&templates::all())
}

/// `GET /api/admin/catalog/services` — todos los servicios en el orden del
/// catálogo, con borrador y versión publicada.
pub async fn index(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let services = Service::find::<Service>(doc! { "deleted_at": null })?.sort(doc! { "position": 1 }).get().await?;
    let services: Vec<ServiceAdmin> = services.into_iter().map(ServiceAdmin::from).collect();
    c.response_ok(&services)
}

/// `GET /api/admin/catalog/services/{id}` — un servicio con su borrador; es
/// lo que usa el preview.
pub async fn show(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let service = find(path_id(c)?).await?;
    c.response_ok(&ServiceAdmin::from(service))
}

/// `POST /api/admin/catalog/services` — body: ver [`ServiceValidator`]. Crea
/// el borrador al final del catálogo, sin publicar. Responde `201`.
pub async fn store(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let req = c.get_body::<ServiceValidator>().await?;
    check_references(&req, None).await?;

    let now = DateTime::now();
    let mut service = Service {
        id: None,
        draft: req.into_content(None),
        published: None,
        published_at: None,
        position: next_position().await?,
        created_at: now,
        updated_at: now,
        deleted_at: None,
    };
    service.create().await?;
    History::record::<SessionUser>(c, service.clone(), None, Create, Some("Service create")).await;

    c.response_created(&ServiceAdmin::from(service))
}

/// `PUT /api/admin/catalog/services/{id}` — mismo body que `store`. Cambia
/// solo el borrador; el cliente sigue viendo lo publicado.
pub async fn update(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let req = c.get_body::<ServiceValidator>().await?;
    let mut service = find(path_id(c)?).await?;
    check_references(&req, service.id).await?;

    let old = json!({ "draft": service.draft });
    service.draft = req.into_content(service.draft.card.image.clone());
    service.update().await?;
    History::record::<SessionUser>(c, service.clone(), Some(old), Update, Some("Service update draft")).await;

    c.response_ok(&ServiceAdmin::from(service))
}

/// `POST /api/admin/catalog/services/{id}/publish` — el borrador pasa a ser lo
/// que ve el cliente. Exige `catalog.publish`.
pub async fn publish(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_PUBLISH).await?;
    let mut service = find(path_id(c)?).await?;

    let old = json!({ "published": service.published });
    service.publish();
    service.update().await?;
    History::record::<SessionUser>(c, service.clone(), Some(old), Update, Some("Service publish")).await;

    c.response_ok(&ServiceAdmin::from(service))
}

/// `POST /api/admin/catalog/services/{id}/unpublish` — saca el servicio del
/// catálogo público; el borrador se conserva. Exige `catalog.publish`.
pub async fn unpublish(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_PUBLISH).await?;
    let mut service = find(path_id(c)?).await?;

    let old = json!({ "published": service.published });
    service.published = None;
    service.published_at = None;
    service.update().await?;
    History::record::<SessionUser>(c, service.clone(), Some(old), Update, Some("Service unpublish")).await;

    c.response_ok(&ServiceAdmin::from(service))
}

/// `DELETE /api/admin/catalog/services/{id}` — borrado lógico; sale del
/// catálogo público. Responde `204`.
pub async fn destroy(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let mut service = find(path_id(c)?).await?;

    service.update_fields(doc! { "deleted_at": DateTime::now() }).await?;
    History::record::<SessionUser>(c, service, None, Delete, Some("Service delete")).await;

    c.response_no_content()
}

/// Nuevo orden del catálogo.
#[derive(Serialize, Deserialize)]
pub struct OrderValidator {
    /// Todos los servicios, en el orden en que se muestran.
    pub ids: Vec<ObjectId>,
}

impl Validator for OrderValidator {
    fn validate(&mut self, c: &mut Context) -> Result<(), ValidationError> {
        rules! {
            self, c,
            ids => [ required(), max(500), is_distinct().msg("the :field field must not repeat services") ],
        }
    }
}

/// `PUT /api/admin/catalog/services/order` — body `{ "ids": [...] }` con
/// todos los servicios en el orden nuevo. Responde `204`.
pub async fn order(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let req = c.get_body::<OrderValidator>().await?;

    let total = Service::find::<Service>(doc! { "deleted_at": null })?.count().await?;
    let found = Service::find::<Service>(doc! { "_id": { "$in": &req.ids }, "deleted_at": null })?.count().await?;
    if found != total || found != req.ids.len() as u64 {
        return Err(ForgeError::unprocessable_entity().message("Send every service exactly once"));
    }

    let coll = Service::coll()?;
    for (position, id) in req.ids.iter().enumerate() {
        coll.update_one(doc! { "_id": id }, doc! { "$set": { "position": position as i32 } })
            .await
            .map_err(|e| ForgeError::internal().caused_by(e).message("Failed to save order"))?;
    }

    c.response_no_content()
}

// ===============================================================================
// Ayudas
// ===============================================================================

/// Servicio no borrado; 404 si no existe.
async fn find(id: ObjectId) -> Result<Service, ForgeError> {
    Service::find::<Service>(doc! { "_id": id, "deleted_at": null })?
        .limit(1)
        .get()
        .await?
        .pop()
        .ok_or_else(|| ForgeError::not_found().message("Service not found"))
}

async fn next_position() -> Result<i32, ForgeError> {
    let last = Service::find::<Service>(doc! { "deleted_at": null })?
        .sort(doc! { "position": -1 })
        .limit(1)
        .get()
        .await?
        .pop();
    Ok(last.map_or(0, |s| s.position + 1))
}

/// Los extras tienen que existir en el catálogo y los recomendados ser otros
/// servicios no borrados. `this` es el servicio que se edita.
async fn check_references(req: &ServiceValidator, this: Option<ObjectId>) -> Result<(), ForgeError> {
    let extra_ids = req.extra_ids();
    if !extra_ids.is_empty() {
        let found = Extra::find::<Extra>(doc! { "_id": { "$in": &extra_ids }, "deleted_at": null })?.count().await?;
        if found != extra_ids.len() as u64 {
            return Err(ForgeError::unprocessable_entity().message("Some extras do not exist"));
        }
    }

    let recommended = req.recommended_ids();
    if this.is_some_and(|id| recommended.contains(&id)) {
        return Err(ForgeError::unprocessable_entity().message("A service cannot recommend itself"));
    }
    if !recommended.is_empty() {
        let found =
            Service::find::<Service>(doc! { "_id": { "$in": &recommended }, "deleted_at": null })?.count().await?;
        if found != recommended.len() as u64 {
            return Err(ForgeError::unprocessable_entity().message("Some recommended services do not exist"));
        }
    }
    Ok(())
}
