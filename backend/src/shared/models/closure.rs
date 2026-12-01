use chrono::NaiveDate;
use ironforge::ODModel;
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

/// Día en que el local cierra (festivo o fecha especial). El cliente no puede
/// reservar ese día; el personal sí.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Closure {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    /// Se guarda como "YYYY-MM-DD", en hora de Colombia. Único.
    pub date: NaiveDate,
    pub reason: String,
    pub created_by: ObjectId,
    pub created_at: DateTime,
}

impl ODModel for Closure {
    fn coll_name() -> &'static str {
        "closures"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }
}
