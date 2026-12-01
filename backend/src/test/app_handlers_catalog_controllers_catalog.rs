use mongodb::bson::doc;

use crate::app::handlers::catalog::controllers::catalog::{CatalogQuery, catalog_filter, escape_regex};

fn query(q: &str, category: &str) -> CatalogQuery {
    CatalogQuery { q: q.into(), category: category.into() }
}

#[test]
fn escape_regex_busca_el_texto_tal_cual() {
    assert_eq!(escape_regex("uñas"), "uñas");
    assert_eq!(escape_regex("2x1 (promo)"), "2x1 \\(promo\\)");
    assert_eq!(escape_regex(".*"), "\\.\\*");
}

#[test]
fn sin_busqueda_solo_filtra_publicados() {
    let filter = catalog_filter(&query("  ", ""));
    assert_eq!(filter, doc! { "deleted_at": null, "published": { "$ne": null }, "published.active": true });
}

#[test]
fn busqueda_y_categoria() {
    let filter = catalog_filter(&query("  gel   semi ", "Manos"));
    let or = filter.get_array("$or").unwrap();
    assert_eq!(or.len(), 3);
    assert_eq!(or[0].as_document().unwrap(), &doc! { "published.name": { "$regex": "gel semi", "$options": "i" } });
    assert_eq!(filter.get_str("published.category").unwrap(), "Manos");
}
