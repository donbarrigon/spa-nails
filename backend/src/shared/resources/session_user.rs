use ironforge::{Authenticatable, ForgeError};
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

use serde_json::Value;

use crate::shared::models::user::{DocumentType, Profile, TwoFactorMethod, User};

/// Copia del usuario que vive en la sesión (RAM y documento de sesión en Mongo).
/// Todo el `User` menos las credenciales: `password` y `remember_token`.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SessionUser {
    pub id: ObjectId,
    pub nickname: String,
    pub name: String,
    /// URL de la imagen (`/storage/...`, relativa al backend); vacía si no tiene.
    pub avatar: String,
    /// Igual que `avatar`.
    pub banner: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub birthdate: Option<DateTime>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub document_type: Option<DocumentType>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub document: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub address: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub city: Option<String>,
    /// `profile.preferences` tal cual (ej. `{ "theme": "dark" }`).
    #[serde(default)]
    pub preferences: Value,
    pub email: String,
    pub phone: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub pending_email: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub pending_phone: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub email_verified_at: Option<DateTime>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub phone_verified_at: Option<DateTime>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub two_factor: Option<TwoFactorMethod>,
    /// Si tiene la app de autenticación confirmada (el secreto nunca sale del servidor).
    #[serde(skip_serializing_if = "Option::is_none")]
    pub totp_confirmed_at: Option<DateTime>,
    /// Si puede iniciar sesión con Google (el `sub` nunca sale del servidor).
    #[serde(default)]
    pub google_linked: bool,
    pub roles: Vec<String>,
    pub permissions: Vec<String>,
    pub created_at: DateTime,
    pub updated_at: DateTime,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub deleted_at: Option<DateTime>,
}

/// Falla si el usuario no está guardado (sin `id`): solo se inicia sesión con usuarios de la base.
impl TryFrom<&User> for SessionUser {
    type Error = ForgeError;

    fn try_from(user: &User) -> Result<Self, Self::Error> {
        let id =
            user.id.ok_or_else(|| ForgeError::internal().message("Cannot create a session for an unsaved user"))?;
        Ok(Self {
            id,
            nickname: user.nickname.clone(),
            name: user.profile.name.clone(),
            avatar: Profile::image_url(&user.profile.avatar),
            banner: Profile::image_url(&user.profile.banner),
            birthdate: user.profile.birthdate,
            document_type: user.profile.document_type,
            document: user.profile.document.clone(),
            address: user.profile.address.clone(),
            city: user.profile.city.clone(),
            preferences: user.profile.preferences.clone(),
            email: user.email.clone(),
            phone: user.phone.clone(),
            pending_email: user.pending_email.clone(),
            pending_phone: user.pending_phone.clone(),
            roles: user.roles.clone(),
            permissions: user.permissions.clone(),
            email_verified_at: user.email_verified_at,
            phone_verified_at: user.phone_verified_at,
            two_factor: user.two_factor,
            totp_confirmed_at: user.totp_confirmed_at,
            google_linked: user.google_sub.is_some(),
            created_at: user.created_at,
            updated_at: user.updated_at,
            deleted_at: user.deleted_at,
        })
    }
}

impl Authenticatable for SessionUser {
    fn auth_id(&self) -> ObjectId {
        self.id
    }

    fn roles(&self) -> &[String] {
        &self.roles
    }

    fn permissions(&self) -> &[String] {
        &self.permissions
    }
}
