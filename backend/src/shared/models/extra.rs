use ironforge::{ForgeError, ODModel};
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

/// Extra del catálogo (figuritas, arte a mano, piedras...). El precio y la
/// duración reales los define cada servicio en `ServiceExtra`; los de aquí
/// solo precargan el formulario.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Extra {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub name: String,
    pub description: String,
    pub category: String,
    pub suggested_price: i64,
    pub suggested_duration_min: u32,
    pub active: bool,
    pub created_at: DateTime,
    pub updated_at: DateTime,
    pub deleted_at: Option<DateTime>,
}

impl ODModel for Extra {
    fn coll_name() -> &'static str {
        "extras"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }

    async fn before_update(&mut self) -> Result<(), ForgeError> {
        self.updated_at = DateTime::now();
        Ok(())
    }
}
