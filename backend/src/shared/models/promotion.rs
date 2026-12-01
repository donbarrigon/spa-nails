use ironforge::{ForgeError, ODModel};
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

/// Promoción sobre uno o varios servicios. Mientras está vigente y publicada,
/// la tarjeta muestra la insignia Promo y el precio tachado.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Promotion {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub title: String,
    pub description: String,
    /// Ruta relativa a la imagen.
    pub image: Option<String>,
    pub service_ids: Vec<ObjectId>,
    pub benefit: PromotionBenefit,
    pub starts_at: DateTime,
    pub ends_at: DateTime,
    /// Va primero en el catálogo hasta esta fecha.
    pub pinned_until: Option<DateTime>,
    /// `None` = borrador. El popup muestra las publicadas después de
    /// `Notifications::promotions_seen_at` del usuario.
    pub published_at: Option<DateTime>,
    pub created_by: ObjectId,
    pub created_at: DateTime,
    pub updated_at: DateTime,
    pub deleted_at: Option<DateTime>,
}

/// Se guarda como `{ "percent": 20 }`, `{ "amount": 10000 }` o
/// `{ "fixed_price": 45000 }`.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum PromotionBenefit {
    Percent(u8),
    /// Pesos que se restan al precio.
    Amount(i64),
    /// Precio final del servicio durante la promoción.
    FixedPrice(i64),
}

impl ODModel for Promotion {
    fn coll_name() -> &'static str {
        "promotions"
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

impl PromotionBenefit {
    /// Precio con la promoción aplicada; nunca menor que 0.
    pub fn apply(self, price: i64) -> i64 {
        let discounted = match self {
            Self::Percent(p) => price - price * i64::from(p.min(100)) / 100,
            Self::Amount(a) => price - a,
            Self::FixedPrice(f) => f,
        };
        discounted.max(0)
    }
}
