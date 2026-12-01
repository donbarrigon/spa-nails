//! Movimientos del saldo a favor: entra por cancelaciones, sale por pagos y devoluciones.

use ironforge::{
    ForgeError,
    migration::{Migration, Schema},
};

pub struct CreateCreditMovements;

impl Migration for CreateCreditMovements {
    fn migration_id(&self) -> &'static str {
        "261128_1012_create_credit_movements"
    }

    fn coll_name(&self) -> &'static str {
        "credit_movements"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.foreign_id("user_id");
            col.int("amount").len(64);
            col.json("kind")
                .description("{ type: cancellation | payment, bill_id } o { type: refund, method, reference }");
            col.foreign_id("registered_by").nullable();
            col.text("note").nullable();
            col.date_time("created_at");

            col.index("user_id,-created_at");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
