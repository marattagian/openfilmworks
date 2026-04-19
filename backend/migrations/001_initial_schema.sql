-- projects
CREATE TABLE projects (
    id          TEXT PRIMARY KEY,
    title       TEXT NOT NULL,
    format      TEXT NOT NULL CHECK(format IN ('feature', 'short', 'series')),
    shoot_start DATE,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- locations
CREATE TABLE locations (
    id          TEXT PRIMARY KEY,
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    address     TEXT,
    notes       TEXT
);

-- sets
CREATE TABLE sets (
    id          TEXT PRIMARY KEY,
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    location_id TEXT REFERENCES locations(id) ON DELETE SET NULL,
    name        TEXT NOT NULL,
    int_ext     TEXT NOT NULL CHECK(int_ext IN ('INT', 'EXT', 'INT/EXT'))
);

-- characters
CREATE TABLE characters (
    id          TEXT PRIMARY KEY,
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    number      INTEGER,
    is_featured BOOLEAN NOT NULL DEFAULT 1,
    notes       TEXT
);

-- scenes
CREATE TABLE scenes (
    id           TEXT PRIMARY KEY,
    project_id   TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    set_id       TEXT NOT NULL REFERENCES sets(id),
    scene_number TEXT NOT NULL,
    day_night    TEXT NOT NULL CHECK(day_night IN ('DAY', 'NIGHT', 'DAWN', 'DUSK')),
    pages        REAL NOT NULL DEFAULT 0.125,
    synopsis     TEXT,
    flags        TEXT NOT NULL DEFAULT '{}',
    script_order INTEGER NOT NULL
);

-- scene_characters
CREATE TABLE scene_characters (
    scene_id     TEXT NOT NULL REFERENCES scenes(id) ON DELETE CASCADE,
    character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    PRIMARY KEY (scene_id, character_id)
);

-- scene_splits
CREATE TABLE scene_splits (
    id       TEXT PRIMARY KEY,
    scene_id TEXT NOT NULL REFERENCES scenes(id) ON DELETE CASCADE,
    part     INTEGER NOT NULL,
    pages    REAL NOT NULL,
    notes    TEXT,
    UNIQUE(scene_id, part)
);

-- element_categories
CREATE TABLE element_categories (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    color      TEXT NOT NULL DEFAULT '#888888'
);

-- elements
CREATE TABLE elements (
    id          TEXT PRIMARY KEY,
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    category_id TEXT NOT NULL REFERENCES element_categories(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    notes       TEXT
);

-- scene_elements
CREATE TABLE scene_elements (
    scene_id     TEXT NOT NULL REFERENCES scenes(id) ON DELETE CASCADE,
    element_id   TEXT NOT NULL REFERENCES elements(id) ON DELETE CASCADE,
    character_id TEXT REFERENCES characters(id) ON DELETE SET NULL,
    notes        TEXT,
    PRIMARY KEY (scene_id, element_id)
);

-- shoot_days
CREATE TABLE shoot_days (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    day_number INTEGER NOT NULL,
    date       DATE,
    is_off     BOOLEAN NOT NULL DEFAULT 0,
    notes      TEXT,
    UNIQUE(project_id, day_number)
);

-- shoot_day_scenes
CREATE TABLE shoot_day_scenes (
    shoot_day_id   TEXT NOT NULL REFERENCES shoot_days(id) ON DELETE CASCADE,
    scene_id       TEXT NOT NULL REFERENCES scenes(id) ON DELETE CASCADE,
    scene_split_id TEXT REFERENCES scene_splits(id) ON DELETE SET NULL,
    order_index    INTEGER NOT NULL,
    board_color    TEXT,
    PRIMARY KEY (shoot_day_id, scene_id)
);

-- índices útiles
CREATE INDEX idx_scenes_project     ON scenes(project_id, script_order);
CREATE INDEX idx_shoot_days_project ON shoot_days(project_id, day_number);
CREATE INDEX idx_elements_category  ON elements(category_id);
