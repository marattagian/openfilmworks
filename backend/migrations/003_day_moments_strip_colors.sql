CREATE TABLE day_moments (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT 0,
    sort_order INTEGER NOT NULL,
    UNIQUE(project_id, name)
);

CREATE TABLE strip_colors (
    id            TEXT PRIMARY KEY,
    project_id    TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    int_ext       TEXT NOT NULL CHECK(int_ext IN ('INT', 'EXT', 'INT/EXT')),
    day_moment_id TEXT NOT NULL REFERENCES day_moments(id) ON DELETE CASCADE,
    color         TEXT NOT NULL DEFAULT '#E8E8E8',
    UNIQUE(project_id, int_ext, day_moment_id)
);

CREATE TABLE scenes_new (
    id            TEXT PRIMARY KEY,
    project_id    TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    set_id        TEXT NOT NULL REFERENCES sets(id),
    scene_number  TEXT NOT NULL,
    day_moment_id TEXT REFERENCES day_moments(id),
    pages         REAL NOT NULL DEFAULT 0.125,
    synopsis      TEXT,
    flags         TEXT NOT NULL DEFAULT '{}',
    script_order  INTEGER NOT NULL
);

INSERT INTO scenes_new (id, project_id, set_id, scene_number, pages, synopsis, flags, script_order)
SELECT id, project_id, set_id, scene_number, pages, synopsis, flags, script_order FROM scenes;

DROP TABLE scenes;
ALTER TABLE scenes_new RENAME TO scenes;

CREATE INDEX idx_scenes_project     ON scenes(project_id, script_order);
CREATE INDEX idx_day_moments_project ON day_moments(project_id, sort_order);
CREATE INDEX idx_strip_colors_project ON strip_colors(project_id);
