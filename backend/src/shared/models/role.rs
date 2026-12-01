use ironforge::{ForgeError, ODModel};
use mongodb::bson::{doc, oid::ObjectId};
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Role {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub name: String,
    pub permissions: Vec<String>,
    pub description: String,
}

impl ODModel for Role {
    fn coll_name() -> &'static str {
        "roles"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }
}

impl Role {
    /// Rol que recibe todo usuario al registrarse.
    pub const CUSTOMER: &'static str = "customer";

    /// Busca el rol por nombre. Si no existe es un error del servidor: el
    /// rol tiene que estar creado en la base.
    pub async fn find_by_name(name: &str) -> Result<Self, ForgeError> {
        Self::find::<Self>(doc! { "name": name })?
            .limit(1)
            .get()
            .await?
            .pop()
            .ok_or_else(|| ForgeError::internal().message(format!("Role not found: {name}")))
    }
}
