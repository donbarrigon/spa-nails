//! Permisos que se pueden asignar a los roles (ej. `catalog.manage`).

use ironforge::{
    ForgeError,
    migration::{Migration, Schema, UniqueType},
};

pub struct CreatePermissions;

impl Migration for CreatePermissions {
    fn migration_id(&self) -> &'static str {
        "261128_1003_create_permissions"
    }

    fn coll_name(&self) -> &'static str {
        "permissions"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("name").len(80).unique(UniqueType::Normal);
            col.string("description");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
