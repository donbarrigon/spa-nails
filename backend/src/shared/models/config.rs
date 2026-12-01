use ironforge::{ForgeError, ODModel};
use mongodb::bson::{doc, oid::ObjectId, to_bson};
use serde::{Deserialize, Serialize, de::DeserializeOwned};
use serde_json::Value;

// ===============================================================================
// Modelo
// ===============================================================================

/// Un dato de configuración de la app. `name` es único.
///
/// No se lee por `name` suelto: cada dato se declara abajo como
/// [`ConfigKey`] con su tipo y su valor por defecto, y se usa con
/// [`Config::get`] y [`Config::set`]. Así un valor con la forma equivocada
/// no se puede guardar desde el código.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Config {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub name: String,
    pub value: Value,
}

/// Declaración de un dato de configuración: nombre en la base, tipo del
/// valor y valor por defecto si no hay documento.
pub struct ConfigKey<T> {
    pub name: &'static str,
    pub default: T,
}

// ===============================================================================
// Datos de configuración
// ===============================================================================

/// Horas antes de la cita hasta las que el cliente cancela o reprograma
/// solo; después tiene que enviar una solicitud.
pub const CHANGE_WINDOW_HOURS: ConfigKey<u32> = ConfigKey { name: "change_window_hours", default: 24 };

/// Minutos después del inicio sin marcar "en atención" para avisar al
/// encargado de que el cliente no llegó.
pub const ARRIVAL_TOLERANCE_MIN: ConfigKey<u32> = ConfigKey { name: "arrival_tolerance_min", default: 15 };

/// Minutos que puede quedar una cita sin confirmar antes de avisar al encargado.
pub const CONFIRMATION_DEADLINE_MIN: ConfigKey<u32> = ConfigKey { name: "confirmation_deadline_min", default: 120 };

/// Minutos antes de la cita para el recordatorio.
pub const REMINDER_MIN: ConfigKey<u32> = ConfigKey { name: "reminder_min", default: 60 };

/// Recargo por cancelación que se propone; quien decide puede cambiarlo.
pub const SUGGESTED_SURCHARGE: ConfigKey<Option<Surcharge>> = ConfigKey { name: "suggested_surcharge", default: None };

/// Zonas donde se atiende a domicilio.
pub const HOME_ZONES: ConfigKey<Vec<HomeZone>> = ConfigKey { name: "home_zones", default: Vec::new() };

/// Se guarda como `{ "percent": 20 }` o `{ "amount": 15000 }`.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum Surcharge {
    /// Porcentaje del valor de lo cancelado.
    Percent(u8),
    /// Pesos.
    Amount(i64),
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct HomeZone {
    pub name: String,
    pub price: i64,
    /// Minutos de viaje de ida; se bloquean antes y después de la cita.
    pub travel_min: u32,
    pub active: bool,
}

impl ODModel for Config {
    fn coll_name() -> &'static str {
        "config"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }
}

impl Config {
    /// Valor guardado, o el de por defecto si no hay documento.
    pub async fn get<T: DeserializeOwned + Clone>(key: &ConfigKey<T>) -> Result<T, ForgeError> {
        let found = Self::find::<Self>(doc! { "name": key.name })?.limit(1).get().await?.pop();
        match found {
            Some(config) => key.parse(config.value),
            None => Ok(key.default.clone()),
        }
    }

    /// Guarda el valor; crea el documento si no existe.
    pub async fn set<T: Serialize>(key: &ConfigKey<T>, value: &T) -> Result<(), ForgeError> {
        let value = to_bson(value)
            .map_err(|e| ForgeError::internal().caused_by(e).message(format!("Invalid config value: {}", key.name)))?;
        Self::coll()?
            .update_one(doc! { "name": key.name }, doc! { "$set": { "value": value } })
            .upsert(true)
            .await
            .map_err(|e| ForgeError::internal().caused_by(e).message("Failed to save config"))?;
        Ok(())
    }
}

impl<T: DeserializeOwned> ConfigKey<T> {
    /// Convierte el valor guardado al tipo de la clave.
    pub fn parse(&self, value: Value) -> Result<T, ForgeError> {
        serde_json::from_value(value)
            .map_err(|e| ForgeError::internal().caused_by(e).message(format!("Invalid config value: {}", self.name)))
    }
}
