//! Cuentas: líneas (servicios, extras, recargos, descuentos) y pagos.

use ironforge::{
    ForgeError,
    migration::{Migration, Schema},
};

pub struct CreateBills;

impl Migration for CreateBills {
    fn migration_id(&self) -> &'static str {
        "261128_1011_create_bills"
    }

    fn coll_name(&self) -> &'static str {
        "bills"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.foreign_id("appointment_id").nullable().index();
            col.object("holder", |h| {
                h.foreign_id("user_id").nullable();
                h.string("name").len(120);
                h.string("phone").len(20);
            });
            col.array_of("lines", |l| {
                l.json("kind").description(
                    "{ type: service | extra | home_service | cancellation_surcharge | manual | discount, ... }",
                );
                l.string("description");
                l.string("person_name").len(120).nullable();
                l.int("unit_price").len(64);
                l.int("quantity").len(32).unsigned();
                l.string("reason").nullable();
                l.foreign_id("added_by").nullable();
            });
            col.boolean("show_names");
            col.int("total").len(64);
            col.enum_("status", &["pending", "paid", "voided"]);
            col.array_of("payments", |p| {
                p.enum_("method", &["cash", "online", "credit"]);
                p.int("amount").len(64);
                p.date_time("paid_at");
                p.foreign_id("registered_by").nullable();
                p.string("provider_ref").nullable();
            });
            col.timestamps();

            col.index("holder.user_id,-created_at");
            col.index("status,-created_at");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
