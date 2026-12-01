//! Permisos que usa la app. Uno nuevo en el código → seed nuevo.

use ironforge::{ForgeError, migration::Seeder};
use mongodb::bson::doc;

use super::insert_by_name;

const PERMISSIONS: &[(&str, &str)] = &[
    ("catalog.manage", "Crear y editar servicios y extras del catálogo"),
    ("catalog.publish", "Publicar y quitar servicios del catálogo"),
];

pub struct Permissions;

impl Seeder for Permissions {
    fn seed_id(&self) -> &'static str {
        "261128_1101_permissions"
    }

    async fn run(&self) -> Result<(), ForgeError> {
        for (name, description) in PERMISSIONS {
            insert_by_name("permissions", name, doc! { "name": name, "description": description }).await?;
        }
        Ok(())
    }
}
