//! Códigos de descuento. El código es único.

use ironforge::{
    ForgeError,
    migration::{Item, Migration, Schema, UniqueType},
};

pub struct CreateDiscountCodes;

impl Migration for CreateDiscountCodes {
    fn migration_id(&self) -> &'static str {
        "261128_1014_create_discount_codes"
    }

    fn coll_name(&self) -> &'static str {
        "discount_codes"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("code").len(40).unique(UniqueType::Normal);
            col.json("value").description("{ percent } | { amount }");
            col.array("service_ids", Item::ObjectId);
            col.date_time("starts_at").nullable();
            col.date_time("ends_at").nullable();
            col.int("max_uses").len(32).unsigned().nullable();
            col.int("max_uses_per_user").len(32).unsigned().nullable();
            col.int("uses").len(32).unsigned();
            col.foreign_id("user_id").nullable().index();
            col.enum_("reason", &["birthday", "compensation", "referral", "cancellation", "other"]);
            col.boolean("active");
            col.foreign_id("created_by");
            col.timestamps();
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
