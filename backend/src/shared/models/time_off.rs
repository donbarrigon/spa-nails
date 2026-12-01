use ironforge::ODModel;
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

/// Rato o días en que un empleado está fuera de servicio (vacaciones, cita
/// médica...). Se resta de su horario al calcular disponibilidad.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TimeOff {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub employee_id: ObjectId,
    pub starts_at: DateTime,
    pub ends_at: DateTime,
    pub reason: String,
    pub created_by: ObjectId,
    pub created_at: DateTime,
}

impl ODModel for TimeOff {
    fn coll_name() -> &'static str {
        "time_off"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }
}
