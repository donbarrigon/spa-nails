//! Historial de cambios: quién, qué colección y qué documento.

use ironforge::{
    ForgeError,
    db::{
        history_migration::{history_migration_down, history_migration_up},
        history_model::HISTORY_COLL,
    },
    migration::{Migration, Schema},
};

pub struct CreateHistory;

impl Migration for CreateHistory {
    fn migration_id(&self) -> &'static str {
        "261128_1006_create_history"
    }

    fn coll_name(&self) -> &'static str {
        HISTORY_COLL
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        history_migration_up()
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        history_migration_down()
    }
}
