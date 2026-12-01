use mongodb::bson::{DateTime, oid::ObjectId};

use crate::shared::models::appointment::{AppointmentItem, ItemExtra, ItemStatus};

fn item(extra_minutes: &[u32], status: ItemStatus) -> AppointmentItem {
    let start = DateTime::from_millis(1_800_000_000_000);
    AppointmentItem {
        id: ObjectId::new(),
        person_name: "Juliana".to_string(),
        service_id: ObjectId::new(),
        service_name: "Manicure".to_string(),
        price: 30_000,
        duration_min: 45,
        extras: extra_minutes
            .iter()
            .map(|&m| ItemExtra { extra_id: ObjectId::new(), name: "Arte".to_string(), price: 5_000, duration_min: m })
            .collect(),
        employee_id: ObjectId::new(),
        employee_chosen: false,
        starts_at: start,
        ends_at: start,
        status,
        alert_sent_at: None,
    }
}

#[test]
fn total_duration_adds_extras() {
    assert_eq!(item(&[], ItemStatus::Pending).total_duration_min(), 45);
    assert_eq!(item(&[10, 20], ItemStatus::Pending).total_duration_min(), 75);
}

#[test]
fn compute_ends_at_uses_total_duration() {
    let i = item(&[15], ItemStatus::Confirmed);
    assert_eq!(i.compute_ends_at().timestamp_millis() - i.starts_at.timestamp_millis(), 60 * 60_000);
}

#[test]
fn only_active_items_block_schedule() {
    for s in [ItemStatus::Pending, ItemStatus::Confirmed, ItemStatus::InService] {
        assert!(item(&[], s).blocks_schedule(), "{s:?}");
    }
    for s in [ItemStatus::Rejected, ItemStatus::Completed, ItemStatus::Cancelled, ItemStatus::NoShow] {
        assert!(!item(&[], s).blocks_schedule(), "{s:?}");
    }
}
