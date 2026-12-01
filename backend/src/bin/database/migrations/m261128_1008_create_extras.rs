//! Extras del catálogo. Cada servicio pone su propio precio y duración.

use ironforge::{
    ForgeError,
    migration::{Migration, Schema},
};

pub struct CreateExtras;

impl Migration for CreateExtras {
    fn migration_id(&self) -> &'static str {
        "261128_1008_create_extras"
    }

    fn coll_name(&self) -> &'static str {
        "extras"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("name").len(60);
            col.string("description").len(300);
            col.string("category").len(40);
            col.int("suggested_price").len(64);
            col.int("suggested_duration_min").len(32).unsigned();
            col.boolean("active");
            col.timestamps();
            col.date_time("deleted_at").nullable();

            col.index("deleted_at,name");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
