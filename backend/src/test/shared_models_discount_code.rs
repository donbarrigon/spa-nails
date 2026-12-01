use crate::shared::models::discount_code::DiscountValue;

#[test]
fn discount_on_percent_and_amount() {
    assert_eq!(DiscountValue::Percent(10).discount_on(60_000), 6_000);
    assert_eq!(DiscountValue::Amount(5_000).discount_on(60_000), 5_000);
}

#[test]
fn discount_on_never_exceeds_amount() {
    assert_eq!(DiscountValue::Amount(90_000).discount_on(60_000), 60_000);
    assert_eq!(DiscountValue::Percent(200).discount_on(60_000), 60_000);
    assert_eq!(DiscountValue::Amount(-1_000).discount_on(60_000), 0);
}
