use ironforge::db::history_model::{ActionType::Update, History};
use ironforge::{Context, ForgeError, LocalStorage, MB, ODModel, UploadLimits, log, session};
use mongodb::bson::{doc, to_bson};
use serde_json::{Value, json};

use crate::app::{
    handlers::users::policies::profile::profile_policy,
    handlers::users::validators::profile::{PreferencesValidator, UpdateProfileValidator},
};
use crate::shared::{
    models::user::{Profile, User},
    resources::session_user::SessionUser,
};

/// `PUT /api/users/profile` — body `{ "nickname", "name", "birthdate", "document_type",
/// "document", "address", "city" }`. Los opcionales van como `""` (o `null` el
/// `document_type`) para borrarlos.
///
/// Exige sesión. Responde el usuario de la sesión actualizado.
pub async fn update(c: &mut Context) -> Result<(), ForgeError> {
    let auth = c.auth::<SessionUser>().await?;
    let req = c.get_body::<UpdateProfileValidator>().await?;
    let mut user = User::get_by_id(auth.user_id).await?;
    profile_policy(c, &user)?;

    if req.nickname != user.nickname
        && User::exists(doc! { "nickname": &req.nickname, "_id": { "$ne": auth.user_id } }).await?
    {
        return Err(ForgeError::conflict().message("Nickname already exists"));
    }

    let old = json!({ "nickname": user.nickname, "profile": personal_data(&user) });
    let document_type = to_bson(&req.document_type)
        .map_err(|e| ForgeError::internal().caused_by(e).message("Invalid document type"))?;
    user.update_fields(doc! {
        "nickname": &req.nickname,
        "profile.name": &req.name,
        "profile.birthdate": req.birthdate(),
        "profile.document_type": document_type,
        "profile.document": non_empty(&req.document),
        "profile.address": non_empty(&req.address),
        "profile.city": non_empty(&req.city),
    })
    .await?;
    session()?.refresh_user(SessionUser::try_from(&user)?).await?;

    History::record::<SessionUser>(c, user.clone(), Some(old), Update, Some("User update profile")).await;

    c.response_ok(&SessionUser::try_from(&user)?)
}

/// `PUT /api/users/profile/preferences` — body `{ "theme": "light" | "dark" }`.
///
/// Exige sesión. Solo cambia las preferencias que llegan; las demás se
/// conservan. Responde el usuario de la sesión actualizado.
pub async fn update_preferences(c: &mut Context) -> Result<(), ForgeError> {
    let auth = c.auth::<SessionUser>().await?;
    let req = c.get_body::<PreferencesValidator>().await?;
    let mut user = User::get_by_id(auth.user_id).await?;
    profile_policy(c, &user)?;

    let old = json!({ "preferences": user.profile.preferences });
    // Los usuarios anteriores a `preferences` lo tienen en `null`.
    let mut preferences = match &user.profile.preferences {
        Value::Object(map) => map.clone(),
        _ => Default::default(),
    };
    preferences.insert("theme".into(), json!(req.theme));

    let preferences =
        to_bson(&preferences).map_err(|e| ForgeError::internal().caused_by(e).message("Invalid preferences"))?;
    user.update_fields(doc! { "profile.preferences": preferences }).await?;
    session()?.refresh_user(SessionUser::try_from(&user)?).await?;

    History::record::<SessionUser>(c, user.clone(), Some(old), Update, Some("User update preferences")).await;

    c.response_ok(&SessionUser::try_from(&user)?)
}

/// `PUT /api/users/profile/avatar` — multipart con el archivo en `avatar`
/// (JPG, PNG o WebP, hasta 2 MB). Reemplaza la foto de perfil.
///
/// Exige sesión. Responde el usuario de la sesión actualizado.
pub async fn update_avatar(c: &mut Context) -> Result<(), ForgeError> {
    update_image(c, ProfileImage::Avatar).await
}

/// `DELETE /api/users/profile/avatar` — quita la foto de perfil.
pub async fn delete_avatar(c: &mut Context) -> Result<(), ForgeError> {
    delete_image(c, ProfileImage::Avatar).await
}

/// `PUT /api/users/profile/banner` — multipart con el archivo en `banner`
/// (JPG, PNG o WebP, hasta 5 MB). Reemplaza la imagen de fondo del perfil.
pub async fn update_banner(c: &mut Context) -> Result<(), ForgeError> {
    update_image(c, ProfileImage::Banner).await
}

/// `DELETE /api/users/profile/banner` — quita la imagen de fondo del perfil.
pub async fn delete_banner(c: &mut Context) -> Result<(), ForgeError> {
    delete_image(c, ProfileImage::Banner).await
}

#[derive(Clone, Copy)]
enum ProfileImage {
    Avatar,
    Banner,
}

impl ProfileImage {
    /// Campo del multipart y nombre en `profile`.
    fn field(self) -> &'static str {
        match self {
            Self::Avatar => "avatar",
            Self::Banner => "banner",
        }
    }

    fn key(self) -> &'static str {
        match self {
            Self::Avatar => "profile.avatar",
            Self::Banner => "profile.banner",
        }
    }

    fn dir(self) -> &'static str {
        match self {
            Self::Avatar => Profile::AVATAR_DIR,
            Self::Banner => Profile::BANNER_DIR,
        }
    }

    fn max_bytes(self) -> u64 {
        match self {
            Self::Avatar => 2 * MB,
            Self::Banner => 5 * MB,
        }
    }

    fn current(self, user: &User) -> &str {
        match self {
            Self::Avatar => &user.profile.avatar,
            Self::Banner => &user.profile.banner,
        }
    }
}

async fn update_image(c: &mut Context, image: ProfileImage) -> Result<(), ForgeError> {
    let auth = c.auth::<SessionUser>().await?;
    let mut user = User::get_by_id(auth.user_id).await?;
    // Antes de leer el body: sin permiso no se escribe nada a disco.
    profile_policy(c, &user)?;

    let field = image.field();
    let mut form =
        c.multipart(UploadLimits::new().require(field, image.max_bytes()).only(["jpg", "png", "webp"])).await?;
    let file = form.require_file(field)?;

    // Primero se guarda el archivo nuevo y la base; el viejo se borra al final,
    // así un fallo en el medio nunca deja al usuario apuntando a un archivo borrado.
    let old = image.current(&user).to_string();
    let storage = LocalStorage::new();
    let path = storage.save_upload(image.dir(), file).await?;
    if let Err(e) = user.update_fields(doc! { image.key(): &path }).await {
        let _ = storage.delete(&path).await;
        return Err(e);
    }
    delete_old(&storage, &old).await;

    finish(c, user, image, old, "User update profile image").await
}

async fn delete_image(c: &mut Context, image: ProfileImage) -> Result<(), ForgeError> {
    let auth = c.auth::<SessionUser>().await?;
    let mut user = User::get_by_id(auth.user_id).await?;
    profile_policy(c, &user)?;

    let old = image.current(&user).to_string();
    user.update_fields(doc! { image.key(): "" }).await?;
    delete_old(&LocalStorage::new(), &old).await;

    finish(c, user, image, old, "User delete profile image").await
}

/// Borra la imagen anterior. Si falla solo queda en el log: la nueva ya está guardada.
async fn delete_old(storage: &LocalStorage, old: &str) {
    let Some(old) = Profile::stored_image(old) else {
        return;
    };
    if let Err(e) = storage.delete(old).await {
        log::warning(
            "Failed to delete the previous profile image",
            Some(json!({ "mod": "profile::delete_old", "path": old, "error": e.message })),
        );
    }
}

async fn finish(
    c: &mut Context,
    user: User,
    image: ProfileImage,
    old: String,
    description: &str,
) -> Result<(), ForgeError> {
    session()?.refresh_user(SessionUser::try_from(&user)?).await?;
    History::record::<SessionUser>(c, user.clone(), Some(json!({ image.field(): old })), Update, Some(description))
        .await;
    c.response_ok(&SessionUser::try_from(&user)?)
}

fn non_empty(value: &str) -> Option<&str> {
    (!value.is_empty()).then_some(value)
}

/// Datos que cambia [`update`], para el historial.
fn personal_data(user: &User) -> Value {
    let p = &user.profile;
    json!({
        "name": p.name,
        "birthdate": p.birthdate,
        "document_type": p.document_type,
        "document": p.document,
        "address": p.address,
        "city": p.city,
    })
}
