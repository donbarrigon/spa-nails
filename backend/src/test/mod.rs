//! Tests de la API pública, uno por archivo: `<módulo>_<archivo>.rs`
//! (ej. `shared/models/user.rs` → `shared_models_user.rs`).
//! Los tests de funciones privadas van en su propio archivo (`#[cfg(test)] mod tests`).

mod app_handlers_catalog_controllers_catalog;
mod app_handlers_users_validators_profile;
mod app_handlers_users_validators_user;
mod shared_models_appointment;
mod shared_models_bill;
mod shared_models_config;
mod shared_models_discount_code;
mod shared_models_promotion;
mod shared_models_service;
mod shared_models_user;
mod shared_services_google;
mod shared_services_totp;

/// Carga `env.json` una sola vez para los tests que lo necesitan (ej. `ForgeError`
/// o lo que use `app.key`). `cargo test` corre desde `backend/`, donde está el archivo.
pub fn init_env() {
    static ONCE: std::sync::Once = std::sync::Once::new();
    ONCE.call_once(|| ironforge::load_env().expect("failed to load env.json for tests"));
}
