//! Usos de los códigos, para contar los usos por cliente.

use ironforge::{
    ForgeError,
    migration::{Migration, Schema},
};

pub struct CreateCodeRedemptions;

impl Migration for CreateCodeRedemptions {
    fn migration_id(&self) -> &'static str {
        "261128_1015_create_code_redemptions"
    }

    fn coll_name(&self) -> &'static str {
        "code_redemptions"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.foreign_id("code_id");
            col.foreign_id("user_id").nullable();
            col.foreign_id("bill_id").index();
            col.int("amount").len(64);
            col.date_time("created_at");

            col.index("code_id,user_id");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
