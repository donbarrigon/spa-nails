//! Citas con sus ítems (uno por servicio y persona). El índice de ítems sirve para buscar cruces de horario por empleado.

use ironforge::{
    ForgeError,
    migration::{Item, Migration, Schema},
};

pub struct CreateAppointments;

impl Migration for CreateAppointments {
    fn migration_id(&self) -> &'static str {
        "261128_1010_create_appointments"
    }

    fn coll_name(&self) -> &'static str {
        "appointments"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.object("holder", |h| {
                h.foreign_id("user_id").nullable();
                h.string("name").len(120);
                h.string("phone").len(20);
            });
            col.array_of("items", |i| {
                i.id();
                i.string("person_name").len(120);
                i.foreign_id("service_id");
                i.string("service_name").len(60);
                i.int("price").len(64);
                i.int("duration_min").len(32).unsigned();
                i.array_of("extras", |e| {
                    e.foreign_id("extra_id");
                    e.string("name").len(60);
                    e.int("price").len(64);
                    e.int("duration_min").len(32).unsigned();
                });
                i.foreign_id("employee_id");
                i.boolean("employee_chosen");
                i.date_time("starts_at");
                i.date_time("ends_at");
                i.enum_(
                    "status",
                    &["pending", "confirmed", "rejected", "in_service", "completed", "cancelled", "no_show"],
                );
                i.date_time("alert_sent_at").nullable();
            });
            col.object("home_service", |h| {
                h.string("address");
                h.string("zone_name").len(60);
                h.int("price").len(64);
                h.int("travel_min").len(32).unsigned();
            })
            .nullable();
            col.boolean("show_names_on_bill");
            col.enum_("payment_method", &["cash", "online", "credit"]).nullable();
            col.enum_("origin", &["client", "staff"]);
            col.foreign_id("created_by").nullable();
            col.array_of("requests", |r| {
                r.id();
                r.json("kind").description("{ type: cancel } o { type: reschedule, preferred_start }");
                r.array("item_ids", Item::ObjectId);
                r.text("reason");
                r.enum_("status", &["pending", "approved", "rejected"]);
                r.int("surcharge").len(64).nullable();
                r.foreign_id("resolved_by").nullable();
                r.date_time("resolved_at").nullable();
                r.date_time("created_at");
            });
            col.date_time("reminder_sent_at").nullable();
            col.timestamps();

            col.index("items.employee_id,items.starts_at,items.ends_at");
            col.index("holder.user_id,-created_at");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
