use ironforge::{ForgeError, ODModel};
use mongodb::bson::{DateTime, oid::ObjectId};
use serde::{Deserialize, Serialize};

// ===============================================================================
// Modelo
// ===============================================================================

/// Servicio del catálogo. Se edita `draft`; al publicar se copia a `published`,
/// que es lo único que ve el cliente. `None` = nunca publicado.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Service {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    pub draft: ServiceContent,
    pub published: Option<ServiceContent>,
    pub published_at: Option<DateTime>,
    /// Orden manual en el catálogo, menor primero. Fuera de `draft` porque
    /// el encargado reordena sin pasar por publicar.
    pub position: i32,
    pub created_at: DateTime,
    pub updated_at: DateTime,
    pub deleted_at: Option<DateTime>,
}

/// Todo lo que se edita y se publica de un servicio.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct ServiceContent {
    pub name: String,
    /// Texto de la tarjeta del catálogo.
    pub short_description: String,
    /// Pesos colombianos, sin decimales.
    pub price: i64,
    pub duration_min: u32,
    pub category: String,
    pub card: Card,
    pub extras: Vec<ServiceExtra>,
    /// Cuerpo del detalle, en orden.
    pub sections: Vec<Section>,
    /// `false` = oculto en el catálogo aunque esté publicado.
    pub active: bool,
}

/// Cómo se ve la tarjeta del catálogo. La estructura es igual para todos;
/// solo cambian fondo, insignia y si es destacado.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Card {
    /// Ruta relativa a la imagen; sin imagen se usa `background`.
    pub image: Option<String>,
    pub background: Background,
    /// "Promo" no va aquí: sale sola de una promoción vigente.
    pub badge: Option<Badge>,
    pub featured: bool,
}

/// Fondos de la paleta de la marca. Se guarda como "rose", "nude", ...
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum Background {
    Rose,
    Nude,
    Lilac,
    Mint,
    Gold,
}

/// Insignias manuales. Se guarda como "new" o "popular".
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum Badge {
    New,
    Popular,
}

/// Extra que ofrece este servicio, con su propio precio y duración.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct ServiceExtra {
    pub extra_id: ObjectId,
    pub price: i64,
    /// Minutos que suma a la cita.
    pub duration_min: u32,
    pub active: bool,
}

/// Bloque del detalle. Se guarda con `"type"`: `{ "type": "process", ... }`.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum Section {
    /// Pasos que se le hacen al cliente, en orden.
    Process {
        title: String,
        steps: Vec<String>,
    },
    /// Muestra los extras activos del servicio; los datos salen de `extras`.
    Extras {
        title: String,
    },
    /// Otros servicios sugeridos.
    Recommended {
        title: String,
        service_ids: Vec<ObjectId>,
    },
    Includes {
        included: Vec<String>,
        excluded: Vec<String>,
    },
    Aftercare {
        text: String,
        /// Cuánto dura el resultado.
        lasts_days: Option<u16>,
        /// Cada cuánto conviene el retoque.
        touch_up_days: Option<u16>,
    },
    /// Contraindicaciones y avisos; se muestran resaltados.
    Warnings {
        items: Vec<String>,
    },
    Faq {
        items: Vec<FaqItem>,
    },
    /// Rutas relativas a las imágenes.
    Gallery {
        images: Vec<String>,
    },
    /// Markdown limitado; nunca HTML crudo.
    Text {
        title: Option<String>,
        body: String,
    },
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct FaqItem {
    pub question: String,
    pub answer: String,
}

impl ODModel for Service {
    fn coll_name() -> &'static str {
        "services"
    }

    fn get_id(&self) -> Option<ObjectId> {
        self.id
    }

    fn set_id(&mut self, id: ObjectId) {
        self.id = Some(id);
    }

    async fn before_update(&mut self) -> Result<(), ForgeError> {
        self.updated_at = DateTime::now();
        Ok(())
    }
}

impl Service {
    /// `true` si el borrador tiene cambios sin publicar.
    pub fn has_unpublished_changes(&self) -> bool {
        self.published.as_ref() != Some(&self.draft)
    }

    pub fn publish(&mut self) {
        self.published = Some(self.draft.clone());
        self.published_at = Some(DateTime::now());
    }
}
