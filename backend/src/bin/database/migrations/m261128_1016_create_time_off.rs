//! Ausencias de los empleados; bloquean su agenda.

use ironforge::{
    ForgeError,
    migration::{Migration, Schema},
};

pub struct CreateTimeOff;

impl Migration for CreateTimeOff {
    fn migration_id(&self) -> &'static str {
        "261128_1016_create_time_off"
    }

    fn coll_name(&self) -> &'static str {
        "time_off"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.foreign_id("employee_id");
            col.date_time("starts_at");
            col.date_time("ends_at");
            col.text("reason");
            col.foreign_id("created_by");
            col.date_time("created_at");

            col.index("employee_id,starts_at,ends_at");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
