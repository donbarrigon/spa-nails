use ironforge::{Auth, Context, ForgeError};

use crate::shared::{models::user::User, resources::session_user::SessionUser};

/// Policy del perfil completo: ver, actualizar y guardar los datos del
/// usuario, la segunda validación, el cambio de contraseña, etc. Solo el
/// propio usuario puede acceder. El perfil público no tiene policy.
///
/// Lee la sesión que el controller ya cargó con `c.auth::<SessionUser>()`;
/// llamarla antes da 401.
pub fn profile_policy(c: &Context, user: &User) -> Result<(), ForgeError> {
    let auth = c.ext::<Auth<SessionUser>>().ok_or_else(ForgeError::unauthorized)?;
    if user.id != Some(auth.user_id) {
        return Err(ForgeError::forbidden());
    }
    Ok(())
}
