//! Configuración de la app: `{ name, value }`, un documento por clave.

use ironforge::{
    ForgeError,
    migration::{Migration, Schema, UniqueType},
};

pub struct CreateConfig;

impl Migration for CreateConfig {
    fn migration_id(&self) -> &'static str {
        "261128_1007_create_config"
    }

    fn coll_name(&self) -> &'static str {
        "config"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("name").len(80).unique(UniqueType::Normal);
            col.json("value").description("cualquier tipo: número, texto, objeto o lista");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
