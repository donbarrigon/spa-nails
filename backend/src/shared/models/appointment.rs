use ironforge::{ForgeError, ODModel};
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

use crate::shared::models::bill::PaymentMethod;

// ===============================================================================
// Modelo
// ===============================================================================

/// Cita. Un titular y varios ítems: cada ítem es una persona, un servicio
/// con sus extras y un empleado. Nombres, precios y duraciones son copias
/// del momento de reservar.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Appointment {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub holder: Holder,
    pub items: Vec<AppointmentItem>,
    pub home_service: Option<HomeService>,
    /// Si la cuenta agrupa las líneas por persona.
    pub show_names_on_bill: bool,
    /// Elegido al reservar; `None` = lo decide al recibir la cuenta.
    pub payment_method: Option<PaymentMethod>,
    pub origin: Origin,
    /// Quién la creó: el cliente o el empleado.
    pub created_by: Option<ObjectId>,
    pub requests: Vec<ChangeRequest>,
    /// Ya se envió el recordatorio de la cita.
    pub reminder_sent_at: Option<DateTime>,
    pub created_at: DateTime,
    pub updated_at: DateTime,
}

/// Quien reserva y paga. Nombre y teléfono se copian al reservar; en un
/// cliente sin registro `user_id` va vacío.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Holder {
    pub user_id: Option<ObjectId>,
    pub name: String,
    /// Formato internacional, ej. `+573001234567`.
    pub phone: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AppointmentItem {
    /// Para cancelar o reprogramar un ítem suelto.
    pub id: ObjectId,
    /// Quien recibe el servicio; solo el nombre.
    pub person_name: String,
    pub service_id: ObjectId,
    pub service_name: String,
    pub price: i64,
    /// Solo del servicio; el total del ítem suma los extras.
    pub duration_min: u32,
    pub extras: Vec<ItemExtra>,
    pub employee_id: ObjectId,
    /// `true` = lo eligió el cliente; `false` = lo asignó el sistema.
    pub employee_chosen: bool,
    pub starts_at: DateTime,
    /// Guardado para buscar choques de horario en Mongo. Recalcular con
    /// [`AppointmentItem::compute_ends_at`] al cambiar extras o inicio.
    pub ends_at: DateTime,
    pub status: ItemStatus,
    /// Ya se avisó al encargado (sin confirmar o no llegó).
    pub alert_sent_at: Option<DateTime>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ItemExtra {
    pub extra_id: ObjectId,
    pub name: String,
    pub price: i64,
    pub duration_min: u32,
}

/// Se guarda como "pending", "confirmed", ...
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum ItemStatus {
    /// Pedida por el cliente; ocupa el horario hasta que el empleado responda.
    Pending,
    Confirmed,
    Rejected,
    InService,
    Completed,
    Cancelled,
    NoShow,
}

/// Domicilio de toda la cita: todo el grupo en la misma dirección. La zona
/// es copia de una de `config::HOME_ZONES`.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct HomeService {
    pub address: String,
    pub zone_name: String,
    pub price: i64,
    pub travel_min: u32,
}

/// Se guarda como "client" o "staff". Las de personal entran confirmadas.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum Origin {
    Client,
    Staff,
}

/// Solicitud fuera de plazo. Mientras está pendiente los ítems conservan su
/// estado y sus bloques.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ChangeRequest {
    pub id: ObjectId,
    pub kind: RequestKind,
    /// Ítems afectados (uno, los de una persona o todos).
    pub item_ids: Vec<ObjectId>,
    pub reason: String,
    pub status: RequestStatus,
    /// Recargo decidido al aprobar una cancelación; genera su propia cuenta.
    pub surcharge: Option<i64>,
    pub resolved_by: Option<ObjectId>,
    pub resolved_at: Option<DateTime>,
    pub created_at: DateTime,
}

/// Se guarda como `{ "type": "cancel" }` o
/// `{ "type": "reschedule", "preferred_start": ... }`.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum RequestKind {
    Cancel,
    /// El horario pedido no se reserva hasta aprobar.
    Reschedule {
        preferred_start: DateTime,
    },
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum RequestStatus {
    Pending,
    Approved,
    Rejected,
}

impl ODModel for Appointment {
    fn coll_name() -> &'static str {
        "appointments"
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

impl AppointmentItem {
    /// Servicio + extras.
    pub fn total_duration_min(&self) -> u32 {
        self.duration_min + self.extras.iter().map(|e| e.duration_min).sum::<u32>()
    }

    pub fn compute_ends_at(&self) -> DateTime {
        let ms = i64::from(self.total_duration_min()) * 60_000;
        DateTime::from_millis(self.starts_at.timestamp_millis() + ms)
    }

    /// Si todavía ocupa horario en la agenda.
    pub fn blocks_schedule(&self) -> bool {
        matches!(self.status, ItemStatus::Pending | ItemStatus::Confirmed | ItemStatus::InService)
    }
}
