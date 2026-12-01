//! Servicios del catálogo: borrador y publicado, en el orden manual (`position`).

use ironforge::{
    ForgeError,
    migration::{Blueprint, Item, Migration, Schema},
};

pub struct CreateServices;

impl Migration for CreateServices {
    fn migration_id(&self) -> &'static str {
        "261128_1009_create_services"
    }

    fn coll_name(&self) -> &'static str {
        "services"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.object("draft", content);
            col.object("published", content).nullable();
            col.date_time("published_at").nullable();
            col.int("position");
            col.timestamps();
            col.date_time("deleted_at").nullable();

            col.index("deleted_at,position");
            col.index("published.active,published.category");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}

/// Contenido de un servicio: se usa igual en `draft` y en `published`.
fn content(c: &mut Blueprint) {
    c.string("name").len(60);
    c.string("short_description").len(160);
    c.int("price").len(64);
    c.int("duration_min").len(32).unsigned();
    c.string("category").len(40);
    c.object("card", |card| {
        card.string("image").nullable();
        card.enum_("background", &["rose", "nude", "lilac", "mint", "gold"]);
        card.enum_("badge", &["new", "popular"]).nullable();
        card.boolean("featured");
    });
    c.array_of("extras", |e| {
        e.foreign_id("extra_id");
        e.int("price").len(64);
        e.int("duration_min").len(32).unsigned();
        e.boolean("active");
    });
    c.array("sections", Item::Json).description("bloques del detalle con `type`: process, extras, recommended, ...");
    c.boolean("active");
}
