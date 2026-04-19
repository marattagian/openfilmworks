-- Este seed no inserta en projects, solo define los templates
-- en Go vamos a tener una función ApplyTemplate(projectID, template)
-- que copia estas categorías al proyecto nuevo.

-- Template "Standard" — equivalente aproximado a Movie Magic
CREATE TABLE IF NOT EXISTS category_templates (
    id       TEXT PRIMARY KEY,
    template TEXT NOT NULL,
    name     TEXT NOT NULL,
    color    TEXT NOT NULL
);

INSERT INTO category_templates VALUES
    ('ct_std_01', 'standard', 'Cast',          '#E8C547'),
    ('ct_std_02', 'standard', 'Stunts',         '#FF6B6B'),
    ('ct_std_03', 'standard', 'Extras',         '#A8E6CF'),
    ('ct_std_04', 'standard', 'Props',          '#85C1E9'),
    ('ct_std_05', 'standard', 'Vehicles',       '#F0A500'),
    ('ct_std_06', 'standard', 'Wardrobe',       '#C39BD3'),
    ('ct_std_07', 'standard', 'Makeup/Hair',    '#F1948A'),
    ('ct_std_08', 'standard', 'Special FX',     '#76D7C4'),
    ('ct_std_09', 'standard', 'VFX',            '#AED6F1'),
    ('ct_std_10', 'standard', 'Animals',        '#A9DFBF'),
    ('ct_std_11', 'standard', 'Art Department', '#FAD7A0'),
    ('ct_std_12', 'standard', 'Music/Sound',    '#D2B4DE');

-- Template "Minimal" — para cortometrajes o proyectos chicos
INSERT INTO category_templates VALUES
    ('ct_min_01', 'minimal', 'Cast',      '#E8C547'),
    ('ct_min_02', 'minimal', 'Props',     '#85C1E9'),
    ('ct_min_03', 'minimal', 'Wardrobe',  '#C39BD3'),
    ('ct_min_04', 'minimal', 'VFX',       '#AED6F1'),
    ('ct_min_05', 'minimal', 'Special',   '#76D7C4');

CREATE TABLE IF NOT EXISTS day_moment_defaults (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL
);

INSERT INTO day_moment_defaults VALUES
    ('dmd_day',     'DAY',     1, 1),
    ('dmd_night',   'NIGHT',   1, 2),
    ('dmd_sunrise', 'SUNRISE', 1, 3),
    ('dmd_sunset',  'SUNSET',  1, 4);
