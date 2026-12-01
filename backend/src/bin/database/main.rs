//! Binario de migraciones: `cargo run --bin migrate -- <comando>`.
//! Ej. `migration`, `migration seed`, `seed`, `migration status`, `migration rollback`, `migration fresh`.
//! `cargo run --bin migrate -- help` lista todos.

mod migrations;
mod seeds;

#[tokio::main]
async fn main() {
    // Igual que el servidor: en desarrollo lee el `env.json` del crate aunque
    // se corra desde la raíz del monorepo.
    #[cfg(debug_assertions)]
    std::env::set_current_dir(env!("CARGO_MANIFEST_DIR")).expect("no se pudo cambiar al directorio del crate");

    ironforge::migration::run(migrations::migrations(), seeds::seeds()).await;
}
