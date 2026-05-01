# CLAUDE.md — Open Filmworks

Documento de arquitectura y contexto para modelos de lenguaje.
Mantener actualizado a medida que el proyecto evoluciona.

---

## Qué es Open Filmworks

Alternativa open source a Movie Magic Scheduling (y a futuro Movie Magic Budgeting).
App de escritorio multiplataforma (Mac y Windows principal, iOS y Android simplificado).
Pensada para producciones donde el software pago no es una opción.
Interfaz moderna, fluida e intuitiva — referencias: Cinapse, Shamel Studio.

---

## Stack tecnológico

| Capa | Tecnología | Notas |
|---|---|---|
| Desktop shell | Tauri 2 | Rust nativo, binarios ~10MB, sin Electron |
| UI | SvelteKit 5 + TypeScript | SPA mode via adapter-static |
| Estilos | CSS custom (variables) | Sin Tailwind, sin shadcn |
| Backend | Go + Chi router | Proceso embebido, arranca con la app |
| ORM/queries | SQLC | Queries SQL → código Go tipado |
| DB local | SQLite (modernc.org/sqlite) | Un proyecto = un archivo .ofws |
| DB colaborativa | PostgreSQL (futuro) | Misma API, distinto driver |
| Móvil | React Native / Expo (futuro) | Versión simplificada |

### Modelo de archivo
Un proyecto = un archivo `.ofws` que es SQLite renombrado.
Autocontenido — incluye guión (BLOB), escenas, personajes, colores, todo.
Al compartir el archivo, el receptor ve exactamente lo mismo.

### Puertos
- Backend Go: `localhost:8765`
- Frontend dev: Tauri WebView (no hay puerto separado en producción)

### Comandos útiles
```bash
# Levantar entorno de desarrollo
ofw   # alias a /Users/marattagian/Documents/Development/openfilmworks/dev.sh

# Compilar backend manualmente
cd backend && go build -o bin/server ./cmd/server/main.go

# Regenerar código SQLC
cd backend && sqlc generate

# Verificar DB
sqlite3 backend/openfilmworks.db ".tables"
```

---

## Estructura del proyecto

```
openfilmworks/
├── dev.sh                        ← Script de desarrollo (alias: ofw)
├── src/                          ← SvelteKit frontend
│   ├── app.css                   ← Variables CSS globales (colores, radios, etc.)
│   ├── app.html                  ← HTML base
│   ├── routes/
│   │   ├── +layout.svelte        ← Importa app.css
│   │   ├── +page.svelte          ← Home (lista de proyectos)
│   │   └── project/[id]/
│   │       └── +page.svelte      ← Pantalla de proyecto
│   └── lib/
│       ├── Home.svelte           ← Grilla de proyectos
│       ├── NewProjectModal.svelte ← Modal crear proyecto (con import guión)
│       └── project/
│           ├── Sidebar.svelte         ← Navegación lateral (íconos)
│           ├── PanelContainer.svelte  ← Sistema de paneles / split view
│           ├── Stripboard.svelte      ← Stripboard con DnD y colores
│           ├── StripColorPopover.svelte ← Config de colores por INT/EXT × momento
│           └── ImportScriptModal.svelte ← Reimportar guión con opción de reemplazar momentos
├── src-tauri/                    ← Shell Tauri (Rust, no tocar salvo config)
└── backend/
    ├── cmd/server/main.go        ← Entry point, rutas Chi
    ├── internal/
    │   ├── db/                   ← Código generado por SQLC (no editar)
    │   ├── handlers/
    │   │   ├── handlers.go       ← CRUD proyectos + lógica de momentos default
    │   │   ├── scenes.go         ← CRUD escenas + order
    │   │   ├── sets.go           ← CRUD sets
    │   │   ├── characters.go     ← Listar personajes
    │   │   ├── day_moments.go    ← CRUD momentos del día
    │   │   ├── strip_colors.go   ← Upsert y list strip colors
    │   │   └── script.go         ← Import FDX/Fountain/PDF + parsers + HTML renderer
    │   └── models/               ← Structs compartidos (vacío por ahora)
    ├── migrations/
    │   ├── 001_initial_schema.sql
    │   ├── 002_seed_categories.sql  ← Templates de categorías + day_moment_defaults
    │   ├── 003_day_moments_strip_colors.sql
    │   └── 004_script_files.sql
    ├── queries/                  ← SQL fuente para SQLC
    │   ├── projects.sql
    │   ├── scenes.sql
    │   ├── sets.sql
    │   ├── characters.sql
    │   ├── scene_characters.sql
    │   ├── day_moments.sql
    │   ├── strip_colors.sql
    │   └── script_files.sql
    └── sqlc.yaml
```

---

## Schema de base de datos

### Núcleo
- **projects** — id, title, format (feature/short/series), shoot_start, created_at, updated_at
- **locations** — id, project_id, name, address, notes
- **sets** — id, project_id, location_id (nullable), name, int_ext (INT/EXT/INT/EXT)

### Guión y breakdown
- **scenes** — id, project_id, set_id, scene_number, day_moment_id (nullable), pages (real, en octavos), synopsis, flags (JSON), script_order
- **characters** — id, project_id, name, number, is_featured, notes
- **scene_characters** — scene_id, character_id (junction)
- **elements** — id, project_id, category_id, name, notes
- **element_categories** — id, project_id, name, color (hex)
- **scene_elements** — scene_id, element_id, character_id (nullable), notes
- **scene_splits** — id, scene_id, part, pages, notes

### Scheduling
- **shoot_days** — id, project_id, day_number, date (nullable), is_off, notes
- **shoot_day_scenes** — shoot_day_id, scene_id, scene_split_id (nullable), order_index, board_color

### Momentos del día y colores
- **day_moments** — id, project_id, name, is_default, sort_order
  - Se crean desde el guión al importar (nombres tal como aparecen, ej: NOCHE, DAY, ATARDECER)
  - Si no hay guión al crear proyecto, se insertan 4 defaults: DAY, NIGHT, SUNRISE, SUNSET
- **strip_colors** — id, project_id, int_ext, day_moment_id, color (hex)
  - 12 combinaciones default (INT/EXT/INT×EXT × 4 momentos)
  - UNIQUE(project_id, int_ext, day_moment_id)

### Guión
- **script_files** — id, project_id, filename, format (fdx/fountain/pdf), content (BLOB), created_at
  - Un solo guión por proyecto (se reemplaza al reimportar)

### Seeds / templates
- **category_templates** — id, template (standard/minimal), name, color
- **day_moment_defaults** — id, name, is_default, sort_order

---

## API REST

Base URL: `http://localhost:8765/api`

### Proyectos
| Método | Ruta | Descripción |
|---|---|---|
| GET | /projects | Listar proyectos |
| POST | /projects | Crear proyecto (JSON o multipart con guión) |
| GET | /projects/:id | Obtener proyecto |
| PUT | /projects/:id | Actualizar proyecto |
| DELETE | /projects/:id | Eliminar proyecto |

### Por proyecto (/projects/:id/...)
| Método | Ruta | Descripción |
|---|---|---|
| GET | /scenes | Listar escenas |
| GET | /scenes/details | Escenas con set, momento (JOIN) |
| POST | /scenes | Crear escena |
| PUT | /scenes/:sceneId | Actualizar escena |
| PATCH | /scenes/:sceneId/order | Actualizar orden |
| DELETE | /scenes/:sceneId | Eliminar escena |
| GET | /sets | Listar sets |
| POST | /sets | Crear set |
| DELETE | /sets/:setId | Eliminar set |
| GET | /characters | Listar personajes |
| GET | /day-moments | Listar momentos del día |
| POST | /day-moments | Crear momento |
| DELETE | /day-moments/:momentId | Eliminar momento |
| GET | /strip-colors | Listar colores (con JOIN a day_moments) |
| POST | /strip-colors | Upsert color |
| GET | /script | Metadata del guión importado |
| GET | /script/html | Guión como HTML (FDX/Fountain) o PDF binario |
| POST | /script | Importar guión (multipart) |
| PUT | /script | Reimportar guión (multipart, con replace_moments flag) |

---

## Funcionalidades implementadas

### Home
- [x] Grilla de proyectos recientes
- [x] Modal de nuevo proyecto con file picker de guión (FDX/Fountain/PDF)
- [x] Pre-populate del título desde nombre de archivo
- [x] Navegación a pantalla de proyecto

### Pantalla de proyecto
- [x] Header con título, formato, botón importar guión y exportar
- [x] Sidebar con íconos (Breakdown, Stripboard, One-liner, + vista custom, colores)
- [x] Sistema de paneles con split view
- [x] Dropdown para elegir módulo en segundo panel
- [x] Popover de configuración de colores de tira

### Stripboard
- [x] Columnas: # escena, INT/EXT, Momento, Set (con sinopsis), Locación, Cast, Páginas
- [x] Colores por combinación INT/EXT × momento del día
- [x] Drag and drop con persistencia de orden
- [x] Actualización de colores en tiempo real al guardar en el popover

### Importación de guión
- [x] Parser FDX (XML) — extrae escenas y personajes
- [x] Parser Fountain — extrae escenas y personajes
- [x] PDF — solo almacenamiento (visor manual)
- [x] Momentos del día creados desde el guión (idioma neutral)
- [x] Personajes sin duplicados
- [x] Numeración automática de escenas sin número
- [x] Reimportación con opción de reemplazar o mantener momentos
- [x] Endpoint /script/html — convierte FDX/Fountain a HTML con clases semánticas

### Colores de tira
- [x] 12 combinaciones default al crear proyecto
- [x] Color picker nativo + input hex
- [x] Botón guardar con indicador de cambios pendientes
- [x] Actualización reactiva del stripboard

---

## Próximo por desarrollar

### En curso
- [ ] **Visor de guión** — componente Svelte que consume /script/html
  - Renderiza HTML con estilos de guión (Courier, encabezados destacados)
  - Visor PDF con PDF.js para archivos PDF
  - Sincronización con escena seleccionada en stripboard (highlight + scroll)

### Breakdown
- [ ] Formulario de breakdown por escena
  - Vista split: guión izquierda, formulario derecha
  - Campos: set, INT/EXT, momento, páginas, sinopsis, flags (VFX, stunts, etc.)
  - Personajes — selección de lista + agregar manualmente
  - Elementos por categoría (props, vestuario, etc.) con colores configurables
  - Templates de categorías: Standard y Minimal
- [ ] Panel lateral de escena (lectura rápida desde stripboard)

### Banners / flags en stripboard
- [ ] Strips especiales sin escena (traslado, almuerzo, setup, etc.)
- [ ] Texto libre, duración estimada, tipo, color propio
- [ ] Schema: tabla `stripboard_banners` o columna `type` en shoot_day_scenes

### Sorting del stripboard
- [ ] Agrupar por set, locación, actores, escenas
- [ ] No destructivo — el orden original se mantiene

### Versiones de stripboard
- [ ] Múltiples versiones por proyecto
- [ ] Schema: tabla `stripboards` con id, project_id, name, is_active
- [ ] Escenas asignadas a versiones específicas

### One-liner / calendario de rodaje
- [ ] Vista de días de rodaje
- [ ] Asignación de escenas a días
- [ ] Cálculo automático de páginas por día

### Exportación
- [ ] PDF del stripboard
- [ ] PDF del one-liner
- [ ] CSV de breakdown

### Colaboración (baja prioridad)
- [ ] Sincronización via PostgreSQL en servidor compartido
- [ ] Máximo ~5 usuarios simultáneos

### Mobile (futuro)
- [ ] React Native / Expo
- [ ] Vista de llamados y calendario
- [ ] Solo lectura en v1

### Budgeting (futuro lejano)
- [ ] Módulo separado dentro del mismo proyecto .ofws
- [ ] Integración con datos del breakdown

---

## Convenciones de código

### Go
- Handlers en archivos separados por dominio (scenes.go, sets.go, etc.)
- Queries SQL en `/queries/*.sql`, código generado en `/internal/db/` (no editar)
- IDs como UUID strings (github.com/google/uuid)
- Errores HTTP siempre con `writeError(w, status, msg)`
- Migraciones numeradas secuencialmente, idempotentes

### Svelte
- Componentes en `src/lib/` agrupados por contexto (`project/`, etc.)
- Variables CSS en `app.css` — usar siempre `var(--bg-primary)` etc., nunca colores hardcodeados
- Fetch directo a `http://localhost:8765/api` — sin capa de abstracción por ahora
- Eventos entre componentes con `createEventDispatcher`

### Naming
- Archivos Go: snake_case
- Componentes Svelte: PascalCase
- Variables CSS: `--bg-*`, `--text-*`, `--border-*`, `--radius-*`
- IDs de DB: UUID v4 como TEXT

---

## Variables de entorno y configuración

Por ahora todo hardcodeado — no hay `.env`.
Puerto del backend: 8765 (definido en `cmd/server/main.go`)
Path de DB: `./openfilmworks.db` relativo al directorio del binario

---

## Notas para el modelo

- Este proyecto se desarrolla de forma iterativa — siempre preguntar antes de cambiar decisiones arquitecturales
- El desarrollador tiene perfil backend/Go y frontend/Svelte, viene de Linux, trabaja en macOS Apple Silicon
- Priorizar UX fluida por sobre completitud de features
- El archivo `.ofws` es sagrado — nunca proponer cambios que rompan la portabilidad del archivo
- Antes de agregar dependencias Go, verificar que compila con `go build ./...`
- Antes de agregar dependencias npm/bun, considerar si realmente es necesaria
- SQLC genera código en `internal/db/` — nunca editar esos archivos manualmente
- Las migraciones son append-only — nunca modificar migraciones existentes, solo agregar nuevas

### Visor de guión — estado actual (actualizado)

* FDX y Fountain: funcionando, renderiza HTML con clases semánticas
* PDF: funcionando via PDF.js (archivos en `/static/pdfjs/`)
  - Zoom con botones +/- y Cmd+scroll
  - Scroll horizontal cuando el zoom supera el ancho de ventana
  - PDF.js cargado via `/static/pdfjs/pdf.global.js` expuesto en `window.pdfjsLib`
* CORS: `ExposedHeaders` incluye `X-Script-Format`, `X-Filename`, `X-Format`
* Backend: `ListScenes` y `ListScenesWithDetails` devuelven `[]` en lugar de `null`
