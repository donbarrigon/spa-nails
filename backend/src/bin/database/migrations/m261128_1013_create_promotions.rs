//! Promociones con vigencia, sobre uno o varios servicios.

use ironforge::{
    ForgeError,
    migration::{Item, Migration, Schema},
};

pub struct CreatePromotions;

impl Migration for CreatePromotions {
    fn migration_id(&self) -> &'static str {
        "261128_1013_create_promotions"
    }

    fn coll_name(&self) -> &'static str {
        "promotions"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("title").len(80);
            col.text("description");
            col.string("image").nullable();
            col.array("service_ids", Item::ObjectId);
            col.json("benefit").description("{ percent } | { amount } | { fixed_price }");
            col.date_time("starts_at");
            col.date_time("ends_at");
            col.date_time("pinned_until").nullable();
            col.date_time("published_at").nullable();
            col.foreign_id("created_by");
            col.timestamps();
            col.date_time("deleted_at").nullable();

            col.index("deleted_at,ends_at");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
