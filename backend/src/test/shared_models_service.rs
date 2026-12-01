use mongodb::bson::oid::ObjectId;
use serde::Serialize;

use crate::shared::models::service::{Section, ServiceExtra};

/// Como lo manda el dashboard: el id en hex plano.
#[derive(Serialize)]
struct Body<'a> {
    extra_id: &'a str,
    price: i64,
    duration_min: u32,
    active: bool,
}

#[test]
fn service_extra_reads_hex_id_from_msgpack() {
    let id = ObjectId::new();
    let hex = id.to_hex();
    let bytes = rmp_serde::to_vec_named(&Body { extra_id: &hex, price: 5000, duration_min: 15, active: true }).unwrap();
    let extra: ServiceExtra = rmp_serde::from_slice(&bytes).unwrap();
    assert_eq!(extra, ServiceExtra { extra_id: id, price: 5000, duration_min: 15, active: true });
}

#[test]
fn service_extra_reads_hex_id_from_json() {
    let id = ObjectId::new();
    let json = format!(r#"{{"extra_id":"{}","price":0,"duration_min":0,"active":false}}"#, id.to_hex());
    let extra: ServiceExtra = serde_json::from_str(&json).unwrap();
    assert_eq!(extra.extra_id, id);
}

#[test]
fn recommended_section_reads_hex_ids() {
    let id = ObjectId::new();
    let json = format!(r#"{{"type":"recommended","title":"Más","service_ids":["{}"]}}"#, id.to_hex());
    let section: Section = serde_json::from_str(&json).unwrap();
    assert!(matches!(section, Section::Recommended { service_ids, .. } if service_ids == vec![id]));
}
