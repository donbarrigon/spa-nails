use ironforge::{ForgeError, ODModel};
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

use crate::shared::models::appointment::Holder;

// ===============================================================================
// Modelo
// ===============================================================================

/// Cuenta ("cuenta" en la interfaz, no factura: la factura electrónica DIAN
/// se conecta aparte). Cada línea es copia del momento; cambiar el catálogo
/// no altera cuentas hechas.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Bill {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    /// La cita de la que sale; también en las de recargo por cancelación.
    pub appointment_id: Option<ObjectId>,
    pub holder: Holder,
    pub lines: Vec<BillLine>,
    /// Si las líneas se muestran agrupadas por persona.
    pub show_names: bool,
    /// Suma de las líneas; guardado para listar y sumar pendientes.
    pub total: i64,
    pub status: BillStatus,
    /// Puede pagarse en partes (saldo a favor + efectivo); queda pagada
    /// cuando la suma llega al total.
    pub payments: Vec<Payment>,
    pub created_at: DateTime,
    pub updated_at: DateTime,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BillLine {
    pub kind: LineKind,
    pub description: String,
    /// Quien recibió el servicio; `None` en líneas de toda la cuenta.
    pub person_name: Option<String>,
    /// Negativo en descuentos.
    pub unit_price: i64,
    pub quantity: u32,
    /// Obligatorio en conceptos manuales, descuentos manuales y recargos.
    pub reason: Option<String>,
    /// Quién la agregó a mano; `None` = salió de la cita.
    pub added_by: Option<ObjectId>,
}

/// Se guarda con `"type"`: `{ "type": "service", "service_id": ... }`.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum LineKind {
    Service {
        service_id: ObjectId,
    },
    Extra {
        extra_id: ObjectId,
    },
    HomeService,
    CancellationSurcharge,
    /// Concepto con precio libre que pone el encargado.
    Manual,
    Discount {
        source: DiscountSource,
    },
}

/// Promoción y código no se combinan: una cuenta lleva a lo sumo uno.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "from", rename_all = "snake_case")]
pub enum DiscountSource {
    Promotion {
        promotion_id: ObjectId,
    },
    Code {
        code_id: ObjectId,
    },
    /// Puesto por el empleado al cerrar el servicio.
    Manual,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum BillStatus {
    Pending,
    Paid,
    /// Anulada; si estaba pagada en línea, lo pagado pasó a saldo a favor
    /// (`CreditKind::Cancellation`).
    Voided,
}

/// Se guarda como "cash", "online" o "credit".
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum PaymentMethod {
    Cash,
    /// Wompi.
    Online,
    /// Saldo a favor; cada pago así tiene su `CreditKind::Payment`.
    Credit,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Payment {
    pub method: PaymentMethod,
    pub amount: i64,
    pub paid_at: DateTime,
    /// Empleado que recibió el efectivo; `None` en pagos en línea.
    pub registered_by: Option<ObjectId>,
    /// ID de la transacción en Wompi, confirmado por el webhook.
    pub provider_ref: Option<String>,
}

impl ODModel for Bill {
    fn coll_name() -> &'static str {
        "bills"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }

    async fn before_create(&mut self) -> Result<(), ForgeError> {
        self.total = self.compute_total();
        Ok(())
    }

    async fn before_update(&mut self) -> Result<(), ForgeError> {
        self.total = self.compute_total();
        self.updated_at = DateTime::now();
        Ok(())
    }
}

impl Bill {
    pub fn compute_total(&self) -> i64 {
        self.lines.iter().map(|l| l.unit_price * i64::from(l.quantity)).sum()
    }

    pub fn paid_amount(&self) -> i64 {
        self.payments.iter().map(|p| p.amount).sum()
    }

    /// Lo que falta por pagar; nunca negativo.
    pub fn amount_due(&self) -> i64 {
        (self.total - self.paid_amount()).max(0)
    }
}
