use mongodb::bson::oid::ObjectId;
use serde::{Deserialize, Serialize};

use crate::shared::models::{
    extra::Extra,
    service::{Card, Section, Service, ServiceContent},
};

/// Tarjeta del catálogo público. Todas tienen la misma estructura.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServiceCard {
    pub id: ObjectId,
    pub name: String,
    pub short_description: String,
    /// Precio exacto del servicio, sin extras.
    pub price: i64,
    pub duration_min: u32,
    pub category: String,
    pub card: Card,
    /// Si ofrece extras: el cliente ve "puede tener costo adicional".
    pub has_extras: bool,
}

/// Detalle público de un servicio. Las secciones van tal cual; las de
/// extras y recomendados se pintan con `extras` y `recommended`.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServiceDetail {
    #[serde(flatten)]
    pub card: ServiceCard,
    pub sections: Vec<Section>,
    /// Extras activos del servicio, con el precio y la duración de este servicio.
    pub extras: Vec<ExtraOption>,
    /// Servicios de las secciones de recomendados que siguen publicados.
    pub recommended: Vec<ServiceCard>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ExtraOption {
    pub extra_id: ObjectId,
    pub name: String,
    pub description: String,
    pub price: i64,
    pub duration_min: u32,
}

impl ServiceCard {
    /// `None` si el servicio no está publicado o no tiene id.
    pub fn from_published(service: &Service) -> Option<Self> {
        let content = service.published.as_ref()?;
        Some(Self::from_content(service.id?, content))
    }

    fn from_content(id: ObjectId, content: &ServiceContent) -> Self {
        Self {
            id,
            name: content.name.clone(),
            short_description: content.short_description.clone(),
            price: content.price,
            duration_min: content.duration_min,
            category: content.category.clone(),
            card: content.card.clone(),
            has_extras: content.extras.iter().any(|e| e.active),
        }
    }
}

impl ServiceDetail {
    /// `extras` son los del catálogo que siguen activos; los que faltan
    /// (borrados o inactivos) no se muestran.
    pub fn from_published(service: &Service, extras: &[Extra], recommended: Vec<ServiceCard>) -> Option<Self> {
        let content = service.published.as_ref()?;
        let extras: Vec<ExtraOption> = content
            .extras
            .iter()
            .filter(|e| e.active)
            .filter_map(|e| {
                let extra = extras.iter().find(|x| x.id == Some(e.extra_id))?;
                Some(ExtraOption {
                    extra_id: e.extra_id,
                    name: extra.name.clone(),
                    description: extra.description.clone(),
                    price: e.price,
                    duration_min: e.duration_min,
                })
            })
            .collect();
        let mut card = ServiceCard::from_content(service.id?, content);
        card.has_extras = !extras.is_empty();
        Some(Self { card, sections: content.sections.clone(), extras, recommended })
    }
}

/// Servicio para el dashboard: borrador, versión publicada y si hay cambios
/// sin publicar.
#[derive(Debug, Clone, Serialize)]
pub struct ServiceAdmin {
    #[serde(flatten)]
    pub service: Service,
    pub has_unpublished_changes: bool,
}

impl From<Service> for ServiceAdmin {
    fn from(service: Service) -> Self {
        Self { has_unpublished_changes: service.has_unpublished_changes(), service }
    }
}
