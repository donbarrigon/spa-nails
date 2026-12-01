//! Roles iniciales. Al registrarse, el usuario recibe `customer` y sus permisos
//! (`Role::CUSTOMER`); sin este rol el registro falla.

use ironforge::{ForgeError, migration::Seeder};
use mongodb::bson::doc;

use super::insert_by_name;

pub struct Roles;

impl Seeder for Roles {
    fn seed_id(&self) -> &'static str {
        "261128_1102_roles"
    }

    async fn run(&self) -> Result<(), ForgeError> {
        let customer: &[&str] = &[];
        insert_by_name(
            "roles",
            "customer",
            doc! { "name": "customer", "permissions": customer, "description": "Cliente: reserva y ve sus citas y cuentas" },
        )
        .await?;
        insert_by_name(
            "roles",
            "admin",
            doc! { "name": "admin", "permissions": ["*"], "description": "Encargado: todos los permisos" },
        )
        .await
    }
}
