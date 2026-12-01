//! Límites de intentos por clave. Mongo los borra al vencer (`expires_at`).

use ironforge::{
    ForgeError,
    migration::{Migration, Schema, UniqueType},
};

pub struct CreateThrottles;

impl Migration for CreateThrottles {
    fn migration_id(&self) -> &'static str {
        "261128_1005_create_throttles"
    }

    fn coll_name(&self) -> &'static str {
        "throttles"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("key").unique(UniqueType::Normal);
            col.int("count").len(32).unsigned();
            col.date_time("expires_at").ttl(0);
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
