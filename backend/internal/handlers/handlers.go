package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfilmworks/backend/internal/db"
)

type Handler struct {
	q *db.Queries
}

func New(q *db.Queries) *Handler {
	return &Handler{q: q}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

var defaultMoments = []struct {
	Name      string
	SortOrder int64
}{
	{"DAY", 1},
	{"NIGHT", 2},
	{"SUNRISE", 3},
	{"SUNSET", 4},
}

var defaultColors = map[string]map[string]string{
	"INT": {
		"DAY":     "#FFF9E6",
		"NIGHT":   "#E8EAF6",
		"SUNRISE": "#FFF3E0",
		"SUNSET":  "#FCE4EC",
	},
	"EXT": {
		"DAY":     "#E8F5E9",
		"NIGHT":   "#E3F2FD",
		"SUNRISE": "#FBE9E7",
		"SUNSET":  "#F3E5F5",
	},
	"INT/EXT": {
		"DAY":     "#F5F5F5",
		"NIGHT":   "#EEEEEE",
		"SUNRISE": "#FFF8E1",
		"SUNSET":  "#FCE4EC",
	},
}

func (h *Handler) createDefaultMomentsAndColors(projectID string, r *http.Request) error {
	momentIDs := map[string]string{}
	for _, m := range defaultMoments {
		moment, err := h.q.CreateDayMoment(r.Context(), db.CreateDayMomentParams{
			ID:        uuid.NewString(),
			ProjectID: projectID,
			Name:      m.Name,
			IsDefault: true,
			SortOrder: m.SortOrder,
		})
		if err != nil {
			return err
		}
		momentIDs[m.Name] = moment.ID
	}

	for intExt, moments := range defaultColors {
		for momentName, color := range moments {
			momentID, ok := momentIDs[momentName]
			if !ok {
				continue
			}
			_, err := h.q.UpsertStripColor(r.Context(), db.UpsertStripColorParams{
				ID:          uuid.NewString(),
				ProjectID:   projectID,
				IntExt:      intExt,
				DayMomentID: momentID,
				Color:       color,
			})
			if err != nil {
				log.Printf("error creando color %s/%s: %v", intExt, momentName, err)
			}
		}
	}
	return nil
}

func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.q.ListProjects(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, projects)
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	hasScript := strings.Contains(contentType, "multipart/form-data")

	var title, format string
	var shootStart *time.Time

	if hasScript {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			writeError(w, http.StatusBadRequest, "error procesando formulario")
			return
		}
		title = r.FormValue("title")
		format = r.FormValue("format")
		if sd := r.FormValue("shoot_start"); sd != "" {
			t, err := time.Parse("2006-01-02", sd)
			if err == nil {
				shootStart = &t
			}
		}
	} else {
		var body struct {
			Title      string     `json:"title"`
			Format     string     `json:"format"`
			ShootStart *time.Time `json:"shoot_start"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "body inválido")
			return
		}
		title = body.Title
		format = body.Format
		shootStart = body.ShootStart
	}

	if title == "" || format == "" {
		writeError(w, http.StatusBadRequest, "título y formato son requeridos")
		return
	}

	project, err := h.q.CreateProject(r.Context(), db.CreateProjectParams{
		ID:         uuid.NewString(),
		Title:      title,
		Format:     format,
		ShootStart: shootStart,
	})
	if err != nil {
		log.Printf("error creando proyecto: %v", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if hasScript {
		// Con guión — importamos y creamos momentos desde el guión
		file, header, err := r.FormFile("script")
		if err == nil {
			defer file.Close()
			ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(header.Filename), "."))
			if ext == "fdx" || ext == "fountain" || ext == "pdf" {
				// Creamos strip colors con momentos del guión después de importar
				result := h.importScriptForProject(r, project.ID, file, header.Filename, ext)
				if result != nil {
					// Creamos strip colors para los momentos que se crearon
					moments, _ := h.q.ListDayMomentsByProject(r.Context(), project.ID)
					for _, m := range moments {
						for _, intExt := range []string{"INT", "EXT", "INT/EXT"} {
							color := defaultColorForIntExt(intExt)
							h.q.UpsertStripColor(r.Context(), db.UpsertStripColorParams{
								ID:          uuid.NewString(),
								ProjectID:   project.ID,
								IntExt:      intExt,
								DayMomentID: m.ID,
								Color:       color,
							})
						}
					}
				}
			}
		}
	} else {
		// Sin guión — creamos momentos default
		if err := h.createDefaultMomentsAndColors(project.ID, r); err != nil {
			log.Printf("error creando momentos default: %v", err)
		}
	}

	writeJSON(w, http.StatusCreated, project)
}

func defaultColorForIntExt(intExt string) string {
	switch intExt {
	case "INT":
		return "#FFF9E6"
	case "EXT":
		return "#E8F5E9"
	default:
		return "#F5F5F5"
	}
}

func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	project, err := h.q.GetProject(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "proyecto no encontrado")
		return
	}
	writeJSON(w, http.StatusOK, project)
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Title      string     `json:"title"`
		Format     string     `json:"format"`
		ShootStart *time.Time `json:"shoot_start"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	project, err := h.q.UpdateProject(r.Context(), db.UpdateProjectParams{
		ID:         id,
		Title:      body.Title,
		Format:     body.Format,
		ShootStart: body.ShootStart,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, project)
}

func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.q.DeleteProject(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
