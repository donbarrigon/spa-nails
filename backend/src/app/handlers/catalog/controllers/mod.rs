pub mod catalog;
pub mod catalog_page;
pub mod dashboard_page;
pub mod extras;
pub mod services;

use ironforge::{Context, ForgeError};
use mongodb::bson::oid::ObjectId;

/// `{id}` de la ruta como `ObjectId`; 404 si no es válido.
fn path_id(c: &Context) -> Result<ObjectId, ForgeError> {
    ObjectId::parse_str(c.require_param("id")?).map_err(|_| ForgeError::not_found())
}
