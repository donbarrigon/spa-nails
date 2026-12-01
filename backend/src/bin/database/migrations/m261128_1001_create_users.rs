//! Usuarios: clientes y empleados (`employee`). Correo, teléfono y apodo únicos; `google_sub` único solo cuando existe (sin Google se guarda `null`).

use ironforge::{
    ForgeError,
    migration::{Item, Migration, Schema, UniqueType},
};
use mongodb::bson::doc;

pub struct CreateUsers;

impl Migration for CreateUsers {
    fn migration_id(&self) -> &'static str {
        "261128_1001_create_users"
    }

    fn coll_name(&self) -> &'static str {
        "users"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.string("nickname").len(30).unique(UniqueType::Normal);
            col.string("email").unique(UniqueType::Normal);
            col.string("phone").len(20).unique(UniqueType::Normal);
            col.string("pending_email").nullable().optional();
            col.string("pending_phone").len(20).nullable().optional();
            col.string("password");
            col.array("roles", Item::String);
            col.array("permissions", Item::String);
            col.object("profile", |p| {
                p.string("avatar");
                p.string("banner");
                p.string("name").len(120);
                p.date("birthdate").nullable();
                p.enum_("document_type", &["CC", "CE", "TI", "PP", "PPT", "NIT"]).nullable();
                p.string("document").len(30).nullable();
                p.string("address").nullable();
                p.string("city").len(80).nullable();
                p.json("preferences").optional();
            });
            col.object("employee", |e| {
                e.string("eps");
                e.string("pension");
                e.array_of("schedule", |d| {
                    d.enum_("day", &["monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"]);
                    d.array_of("ranges", |r| {
                        r.string("start").len(8).description("HH:MM:SS");
                        r.string("end").len(8).description("HH:MM:SS");
                    });
                });
                e.object("skills", |s| {
                    s.array("service_ids", Item::ObjectId);
                    s.array("extra_ids", Item::ObjectId);
                    s.boolean("home_service");
                });
            })
            .nullable();
            col.string("remember_token").nullable();
            col.date_time("email_verified_at").nullable();
            col.date_time("phone_verified_at").nullable();
            col.enum_("two_factor", &["email", "whatsapp", "totp"]).nullable().optional();
            col.string("totp_secret").nullable().optional();
            col.date_time("totp_confirmed_at").nullable().optional();
            col.int("totp_last_step").len(64).nullable().optional();
            col.string("google_sub").nullable().optional();
            col.object("notifications", |n| {
                n.array("appointments", Item::String).description("canales: email, whatsapp");
                n.array_of("promotions", |c| {
                    c.enum_("channel", &["email", "whatsapp"]);
                    c.date_time("granted_at");
                });
                n.date_time("promotions_seen_at").nullable();
            })
            .optional();
            col.timestamps();
            col.date_time("deleted_at").nullable();

            col.unique("google_sub", UniqueType::Partial(doc! { "google_sub": { "$type": "string" } }));
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
