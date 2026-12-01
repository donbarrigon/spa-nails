//! Tokens y códigos de un solo uso. Mongo los borra al vencer (`expires_at`).

use ironforge::{
    ForgeError,
    migration::{Migration, Schema},
};

pub struct CreateTokens;

impl Migration for CreateTokens {
    fn migration_id(&self) -> &'static str {
        "261128_1004_create_tokens"
    }

    fn coll_name(&self) -> &'static str {
        "tokens"
    }

    async fn up(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::create_collection(|col| {
            col.id();
            col.foreign_id("user_id");
            col.enum_(
                "token_type",
                &[
                    "verify_email",
                    "reset_password",
                    "verify_phone",
                    "reset_password_code",
                    "second_factor",
                    "login_challenge",
                    "change_email",
                    "change_phone",
                    "revert_email",
                    "revert_phone",
                ],
            );
            col.string("token_hash").len(64).index();
            col.json("data").optional();
            col.int("attempts").len(32).unsigned();
            col.date_time("expires_at").ttl(0);
            col.date_time("created_at");

            col.index("user_id,token_type");
        }))
    }

    async fn down(&self) -> Result<Schema, ForgeError> {
        Ok(Schema::drop_collection())
    }
}
