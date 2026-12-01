use serde_json::json;

use crate::shared::models::config::{CHANGE_WINDOW_HOURS, HOME_ZONES, HomeZone, SUGGESTED_SURCHARGE, Surcharge};
use crate::test::init_env;

#[test]
fn parse_reads_value_with_key_type() {
    assert_eq!(CHANGE_WINDOW_HOURS.parse(json!(12)).unwrap(), 12);
    assert_eq!(SUGGESTED_SURCHARGE.parse(json!({ "percent": 20 })).unwrap(), Some(Surcharge::Percent(20)));
    assert_eq!(SUGGESTED_SURCHARGE.parse(json!(null)).unwrap(), None);
    assert_eq!(
        HOME_ZONES.parse(json!([{ "name": "Norte", "price": 15000, "travel_min": 30, "active": true }])).unwrap(),
        vec![HomeZone { name: "Norte".to_string(), price: 15_000, travel_min: 30, active: true }]
    );
}

#[test]
fn parse_rejects_value_with_wrong_shape() {
    init_env();
    assert!(CHANGE_WINDOW_HOURS.parse(json!("24 horas")).is_err());
    assert!(CHANGE_WINDOW_HOURS.parse(json!(-1)).is_err());
    assert!(SUGGESTED_SURCHARGE.parse(json!({ "percent": "veinte" })).is_err());
}
