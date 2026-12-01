use ironforge::{Auth, Context, ForgeError};

use crate::shared::resources::session_user::SessionUser;

/// Exige sesión (401) y el permiso del catálogo (403). Devuelve la sesión
/// para que el controller no la vuelva a pedir.
pub async fn catalog_policy(c: &mut Context, permission: &str) -> Result<Auth<SessionUser>, ForgeError> {
    let auth = c.auth::<SessionUser>().await?;
    auth.can(permission)?;
    Ok(auth)
}
