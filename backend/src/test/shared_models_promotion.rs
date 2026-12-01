use crate::shared::models::promotion::PromotionBenefit;

#[test]
fn apply_percent_discounts_price() {
    assert_eq!(PromotionBenefit::Percent(20).apply(50_000), 40_000);
}

#[test]
fn apply_amount_and_fixed_price() {
    assert_eq!(PromotionBenefit::Amount(10_000).apply(50_000), 40_000);
    assert_eq!(PromotionBenefit::FixedPrice(35_000).apply(50_000), 35_000);
}

#[test]
fn apply_never_goes_below_zero() {
    assert_eq!(PromotionBenefit::Amount(80_000).apply(50_000), 0);
    assert_eq!(PromotionBenefit::Percent(150).apply(50_000), 0);
}
