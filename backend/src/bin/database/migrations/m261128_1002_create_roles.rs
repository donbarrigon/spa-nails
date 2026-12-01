//! Roles con sus permisos. Al registrarse se copia el rol `customer` al usuario.

use ironforge::{
    ForgeError,
    migration::{Item, Migration, Schema, UniqueType},
};

pub struct CreateRoles;

impl Migration for CreateRoles {
    fn migration_id(&self) -> &'static str {
        "261128_1002_create_roles"
    }

    fn coll_name(&self) -> &'static str {
        "roles"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("name").len(50).unique(UniqueType::Normal);
            col.array("permissions", Item::String);
            col.string("description");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
