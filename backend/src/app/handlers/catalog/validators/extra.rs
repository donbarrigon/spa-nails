use ironforge::{Context, ValidationError, Validator};
use ironforge_macros::rules;
use mongodb::bson::DateTime;
use serde::{Deserialize, Serialize};

use crate::app::handlers::catalog::validators::service::collapse_spaces;
use crate::shared::models::extra::Extra;

/// Precio máximo de un servicio o extra, en pesos.
pub const MAX_PRICE: i64 = 10_000_000;
/// Duración máxima de un servicio o extra, en minutos.
pub const MAX_DURATION_MIN: u32 = 480;

/// Crear o editar un extra del catálogo.
#[derive(Serialize, Deserialize)]
pub struct ExtraValidator {
    pub name: String,
    #[serde(default)]
    pub description: String,
    pub category: String,
    pub suggested_price: i64,
    pub suggested_duration_min: u32,
    #[serde(default = "default_true")]
    pub active: bool,
}

fn default_true() -> bool {
    true
}

impl Validator for ExtraValidator {
    fn prepare_for_validation(&mut self, _: &mut Context) -> Result<(), ValidationError> {
        self.name = collapse_spaces(&self.name);
        self.description = self.description.trim().to_string();
        self.category = collapse_spaces(&self.category);
        Ok(())
    }

    fn validate(&mut self, c: &mut Context) -> Result<(), ValidationError> {
        rules! {
            self, c,
            name => [ required(), min(2), max(60) ],
            description => [ max(300) ],
            category => [ required(), max(40) ],
            suggested_price => [ between(0, MAX_PRICE) ],
            suggested_duration_min => [ between(0, MAX_DURATION_MIN) ],
        }
    }
}

impl ExtraValidator {
    pub fn into_new(self) -> Extra {
        let now = DateTime::now();
        Extra {
            id: None,
            name: self.name,
            description: self.description,
            category: self.category,
            suggested_price: self.suggested_price,
            suggested_duration_min: self.suggested_duration_min,
            active: self.active,
            created_at: now,
            updated_at: now,
            deleted_at: None,
        }
    }

    pub fn apply_to(self, extra: &mut Extra) {
        extra.name = self.name;
        extra.description = self.description;
        extra.category = self.category;
        extra.suggested_price = self.suggested_price;
        extra.suggested_duration_min = self.suggested_duration_min;
        extra.active = self.active;
    }
}
