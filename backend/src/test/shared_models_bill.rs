use mongodb::bson::{DateTime, oid::ObjectId};

use crate::shared::models::{
    appointment::Holder,
    bill::{Bill, BillLine, BillStatus, DiscountSource, LineKind, Payment, PaymentMethod},
};

fn line(kind: LineKind, unit_price: i64, quantity: u32) -> BillLine {
    BillLine { kind, description: String::new(), person_name: None, unit_price, quantity, reason: None, added_by: None }
}

fn bill(payments: Vec<Payment>) -> Bill {
    let now = DateTime::now();
    let mut bill = Bill {
        id: None,
        appointment_id: None,
        holder: Holder { user_id: None, name: "Erika".to_string(), phone: "+573001234567".to_string() },
        lines: vec![
            line(LineKind::Service { service_id: ObjectId::new() }, 30_000, 2),
            line(LineKind::Extra { extra_id: ObjectId::new() }, 2_000, 3),
            line(LineKind::Discount { source: DiscountSource::Manual }, -6_000, 1),
        ],
        show_names: true,
        total: 0,
        status: BillStatus::Pending,
        payments,
        created_at: now,
        updated_at: now,
    };
    bill.total = bill.compute_total();
    bill
}

fn payment(method: PaymentMethod, amount: i64) -> Payment {
    Payment { method, amount, paid_at: DateTime::now(), registered_by: None, provider_ref: None }
}

#[test]
fn compute_total_sums_lines_with_quantity_and_discounts() {
    assert_eq!(bill(vec![]).compute_total(), 60_000);
}

#[test]
fn amount_due_subtracts_partial_payments() {
    let b = bill(vec![payment(PaymentMethod::Credit, 20_000), payment(PaymentMethod::Cash, 15_000)]);
    assert_eq!(b.paid_amount(), 35_000);
    assert_eq!(b.amount_due(), 25_000);
}

#[test]
fn amount_due_is_never_negative() {
    assert_eq!(bill(vec![payment(PaymentMethod::Online, 70_000)]).amount_due(), 0);
}
