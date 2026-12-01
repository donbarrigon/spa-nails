//! Festivos y cierres del local: un día por documento.

use ironforge::{
    ForgeError,
    migration::{Migration, Schema, UniqueType},
};

pub struct CreateClosures;

impl Migration for CreateClosures {
    fn migration_id(&self) -> &'static str {
        "261128_1017_create_closures"
    }

    fn coll_name(&self) -> &'static str {
        "closures"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("date").len(10).description("YYYY-MM-DD").unique(UniqueType::Normal);
            col.string("reason");
            col.foreign_id("created_by");
            col.date_time("created_at");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
