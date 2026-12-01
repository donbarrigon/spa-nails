use ironforge::db::history_model::{
    ActionType::{Create, Delete, Update},
    History,
};
use ironforge::{Context, ForgeError, ODModel};
use mongodb::bson::{DateTime, doc, oid::ObjectId};
use serde_json::json;

use crate::app::handlers::catalog::{
    PERMISSION_MANAGE, controllers::path_id, policies::catalog::catalog_policy, validators::extra::ExtraValidator,
};
use crate::shared::models::extra::Extra;
use crate::shared::resources::session_user::SessionUser;

/// `GET /api/admin/catalog/extras` — todos los extras (activos e inactivos),
/// por nombre. Exige `catalog.manage`.
pub async fn index(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let extras = Extra::find::<Extra>(doc! { "deleted_at": null })?.sort(doc! { "name": 1 }).get().await?;
    c.response_ok(&extras)
}

/// `POST /api/admin/catalog/extras` — body `{ "name", "description", "category",
/// "suggested_price", "suggested_duration_min", "active" }`. Responde `201`.
pub async fn store(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let req = c.get_body::<ExtraValidator>().await?;

    let mut extra = req.into_new();
    extra.create().await?;
    History::record::<SessionUser>(c, extra.clone(), None, Create, Some("Extra create")).await;

    c.response_created(&extra)
}

/// `PUT /api/admin/catalog/extras/{id}` — mismo body que `store`. El precio y
/// la duración sugeridos no cambian los que ya tiene cada servicio.
pub async fn update(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let req = c.get_body::<ExtraValidator>().await?;
    let mut extra = find(path_id(c)?).await?;

    let old = json!(extra);
    req.apply_to(&mut extra);
    extra.update().await?;
    History::record::<SessionUser>(c, extra.clone(), Some(old), Update, Some("Extra update")).await;

    c.response_ok(&extra)
}

/// `DELETE /api/admin/catalog/extras/{id}` — borrado lógico. Los servicios que
/// lo tenían dejan de mostrarlo. Responde `204`.
pub async fn destroy(c: &mut Context) -> Result<(), ForgeError> {
    catalog_policy(c, PERMISSION_MANAGE).await?;
    let mut extra = find(path_id(c)?).await?;

    extra.update_fields(doc! { "deleted_at": DateTime::now() }).await?;
    History::record::<SessionUser>(c, extra, None, Delete, Some("Extra delete")).await;

    c.response_no_content()
}

/// Extra no borrado; 404 si no existe.
async fn find(id: ObjectId) -> Result<Extra, ForgeError> {
    Extra::find::<Extra>(doc! { "_id": id, "deleted_at": null })?
        .limit(1)
        .get()
        .await?
        .pop()
        .ok_or_else(|| ForgeError::not_found().message("Extra not found"))
}
