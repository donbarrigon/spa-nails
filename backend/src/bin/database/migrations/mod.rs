//! Migraciones en orden de id. Cada archivo crea una colección.

use ironforge::migration::DynMigration;

mod m261128_1001_create_users;
mod m261128_1002_create_roles;
mod m261128_1003_create_permissions;
mod m261128_1004_create_tokens;
mod m261128_1005_create_throttles;
mod m261128_1006_create_history;
mod m261128_1007_create_config;
mod m261128_1008_create_extras;
mod m261128_1009_create_services;
mod m261128_1010_create_appointments;
mod m261128_1011_create_bills;
mod m261128_1012_create_credit_movements;
mod m261128_1013_create_promotions;
mod m261128_1014_create_discount_codes;
mod m261128_1015_create_code_redemptions;
mod m261128_1016_create_time_off;
mod m261128_1017_create_closures;

pub fn migrations() -> Vec<Box<dyn DynMigration>> {
    vec![
        Box::new(m261128_1001_create_users::CreateUsers),
        Box::new(m261128_1002_create_roles::CreateRoles),
        Box::new(m261128_1003_create_permissions::CreatePermissions),
        Box::new(m261128_1004_create_tokens::CreateTokens),
        Box::new(m261128_1005_create_throttles::CreateThrottles),
        Box::new(m261128_1006_create_history::CreateHistory),
        Box::new(m261128_1007_create_config::CreateConfig),
        Box::new(m261128_1008_create_extras::CreateExtras),
        Box::new(m261128_1009_create_services::CreateServices),
        Box::new(m261128_1010_create_appointments::CreateAppointments),
        Box::new(m261128_1011_create_bills::CreateBills),
        Box::new(m261128_1012_create_credit_movements::CreateCreditMovements),
        Box::new(m261128_1013_create_promotions::CreatePromotions),
        Box::new(m261128_1014_create_discount_codes::CreateDiscountCodes),
        Box::new(m261128_1015_create_code_redemptions::CreateCodeRedemptions),
        Box::new(m261128_1016_create_time_off::CreateTimeOff),
        Box::new(m261128_1017_create_closures::CreateClosures),
    ]
}
