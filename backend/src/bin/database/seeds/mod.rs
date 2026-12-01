//! Datos iniciales en orden de id. Cada uno corre una sola vez.

use ironforge::{ForgeError, db::mongo_odm::odm, migration::DynSeeder};
use mongodb::bson::{Document, doc};

mod s261128_1101_permissions;
mod s261128_1102_roles;

pub fn seeds() -> Vec<Box<dyn DynSeeder>> {
    vec![Box::new(s261128_1101_permissions::Permissions), Box::new(s261128_1102_roles::Roles)]
}

/// Inserta el documento con ese `name` si no existe. Si ya existe no lo toca,
/// así no pisa lo que se haya cambiado a mano.
async fn insert_by_name(coll: &str, name: &str, fields: Document) -> Result<(), ForgeError> {
    odm()?
        .coll::<Document>(coll)
        .update_one(doc! { "name": name }, doc! { "$setOnInsert": fields })
        .upsert(true)
        .await
        .map_err(|e| ForgeError::internal().caused_by(e).message(format!("Failed to seed {coll}.{name}")))?;
    Ok(())
}
