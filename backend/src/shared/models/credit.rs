use ironforge::ODModel;
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

/// Movimiento del saldo a favor de un usuario. El saldo es la suma de sus
/// movimientos: positivos entran, negativos salen. Solo usuarios registrados;
/// un cliente sin cuenta no tiene dónde guardar saldo.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreditMovement {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub user_id: ObjectId,
    /// Pesos; positivo = entra al saldo, negativo = sale.
    pub amount: i64,
    pub kind: CreditKind,
    /// Empleado que lo registró; `None` = lo hizo el sistema.
    pub registered_by: Option<ObjectId>,
    pub note: Option<String>,
    pub created_at: DateTime,
}

/// Se guarda con `"type"`: `{ "type": "cancellation", "bill_id": ... }`.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum CreditKind {
    /// Pago en línea de una cita cancelada que pasa a saldo (+).
    Cancellation { bill_id: ObjectId },
    /// Saldo usado para pagar una cuenta (−).
    Payment { bill_id: ObjectId },
    /// Devolución hecha por el encargado fuera de la app (−).
    Refund { method: RefundMethod, reference: Option<String> },
}

/// Cómo se devolvió el dinero. Se guarda como "cash", "transfer", ...
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum RefundMethod {
    Cash,
    Transfer,
    Nequi,
    /// Reverso del pago en Wompi.
    Wompi,
}

impl ODModel for CreditMovement {
    fn coll_name() -> &'static str {
        "credit_movements"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }
}

impl CreditMovement {
    /// Saldo resultante de una lista de movimientos.
    pub fn balance(movements: &[Self]) -> i64 {
        movements.iter().map(|m| m.amount).sum()
    }
}
