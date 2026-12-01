//! Plantillas de secciones para crear un servicio. No se guardan: el
//! dashboard las pide, precarga las secciones en el formulario y el admin
//! las completa, agrega o quita antes de guardar.

use serde::Serialize;

use crate::shared::models::service::Section;

#[derive(Debug, Serialize)]
pub struct Template {
    pub key: &'static str,
    pub name: &'static str,
    pub sections: Vec<Section>,
}

pub fn all() -> Vec<Template> {
    vec![
        Template { key: "basic", name: "Servicio básico", sections: vec![process(), aftercare()] },
        Template {
            key: "with_extras",
            name: "Servicio con extras",
            sections: vec![
                process(),
                Section::Extras { title: "Agrégale".into() },
                aftercare(),
                Section::Recommended { title: "También te puede gustar".into(), service_ids: Vec::new() },
            ],
        },
        Template {
            key: "treatment",
            name: "Tratamiento",
            sections: vec![
                Section::Includes { included: Vec::new(), excluded: Vec::new() },
                process(),
                Section::Warnings { items: Vec::new() },
                aftercare(),
            ],
        },
        Template { key: "blank", name: "En blanco", sections: Vec::new() },
    ]
}

fn process() -> Section {
    Section::Process { title: "Así lo hacemos".into(), steps: Vec::new() }
}

fn aftercare() -> Section {
    Section::Aftercare { text: String::new(), lasts_days: None, touch_up_days: None }
}
