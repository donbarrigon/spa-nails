use ironforge::{ForgeError, ODModel};
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

/// Código de descuento. Cada uso queda en `CodeRedemption`; `uses` se sube
/// con un `find_one_and_update` condicionado a `max_uses` para que dos
/// cuentas no gasten el último uso a la vez.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DiscountCode {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    /// En mayúsculas. Único.
    pub code: String,
    pub value: DiscountValue,
    /// Servicios donde vale; vacío = toda la cuenta.
    pub service_ids: Vec<ObjectId>,
    pub starts_at: Option<DateTime>,
    pub ends_at: Option<DateTime>,
    /// `None` = sin límite.
    pub max_uses: Option<u32>,
    pub max_uses_per_user: Option<u32>,
    pub uses: u32,
    /// Solo lo puede usar este usuario; `None` = cualquiera.
    pub user_id: Option<ObjectId>,
    pub reason: CodeReason,
    pub active: bool,
    pub created_by: ObjectId,
    pub created_at: DateTime,
    pub updated_at: DateTime,
}

/// Se guarda como `{ "percent": 10 }` o `{ "amount": 5000 }`.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum DiscountValue {
    Percent(u8),
    Amount(i64),
}

/// Por qué se dio el código; para informes.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum CodeReason {
    Birthday,
    Compensation,
    Referral,
    /// El local canceló la cita.
    Cancellation,
    Other,
}

/// Un uso de un código en una cuenta.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CodeRedemption {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub code_id: ObjectId,
    pub user_id: Option<ObjectId>,
    pub bill_id: ObjectId,
    /// Pesos descontados.
    pub amount: i64,
    pub created_at: DateTime,
}

impl ODModel for DiscountCode {
    fn coll_name() -> &'static str {
        "discount_codes"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }

    async fn before_create(&mut self) -> Result<(), ForgeError> {
        self.code = self.code.trim().to_uppercase();
        Ok(())
    }

    async fn before_update(&mut self) -> Result<(), ForgeError> {
        self.updated_at = DateTime::now();
        Ok(())
    }
}

impl ODModel for CodeRedemption {
    fn coll_name() -> &'static str {
        "code_redemptions"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }
}

impl DiscountValue {
    /// Pesos a descontar de `amount`; nunca más que `amount`.
    pub fn discount_on(self, amount: i64) -> i64 {
        let d = match self {
            Self::Percent(p) => amount * i64::from(p.min(100)) / 100,
            Self::Amount(a) => a,
        };
        d.clamp(0, amount.max(0))
    }
}
