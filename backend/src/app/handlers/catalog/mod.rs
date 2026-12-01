//! Catálogo: servicios y extras. El público ve lo publicado; el dashboard
//! edita borradores y publica con permisos.

pub mod controllers;
pub mod policies;
pub mod templates;
pub mod validators;
pub mod views;

/// Crear y editar servicios (borrador) y extras, y reordenar el catálogo.
pub const PERMISSION_MANAGE: &str = "catalog.manage";
/// Publicar o despublicar servicios.
pub const PERMISSION_PUBLISH: &str = "catalog.publish";
