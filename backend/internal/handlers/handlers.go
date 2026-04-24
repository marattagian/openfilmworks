package handlers

import (
	"encoding/json"
	"log"
	"net/http"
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

func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.q.ListProjects(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, projects)
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title      string     `json:"title"`
		Format     string     `json:"format"`
		ShootStart *time.Time `json:"shoot_start"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}

	project, err := h.q.CreateProject(r.Context(), db.CreateProjectParams{
		ID:         uuid.NewString(),
		Title:      body.Title,
		Format:     body.Format,
		ShootStart: body.ShootStart,
	})
	if err != nil {
		log.Printf("error creando proyecto: %v", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	log.Printf("proyecto creado: %s", project.ID)

	momentIDs := map[string]string{}
	for _, m := range defaultMoments {
		log.Printf("creando momento: %s", m.Name)
		moment, err := h.q.CreateDayMoment(r.Context(), db.CreateDayMomentParams{
			ID:        uuid.NewString(),
			ProjectID: project.ID,
			Name:      m.Name,
			IsDefault: true,
			SortOrder: m.SortOrder,
		})
		if err != nil {
			log.Printf("error creando momento %s: %v", m.Name, err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		momentIDs[m.Name] = moment.ID
		log.Printf("momento creado: %s -> %s", m.Name, moment.ID)
	}

	for intExt, moments := range defaultColors {
		for momentName, color := range moments {
			momentID, ok := momentIDs[momentName]
			if !ok {
				continue
			}
			_, err := h.q.UpsertStripColor(r.Context(), db.UpsertStripColorParams{
				ID:          uuid.NewString(),
				ProjectID:   project.ID,
				IntExt:      intExt,
				DayMomentID: momentID,
				Color:       color,
			})
			if err != nil {
				log.Printf("error creando color %s/%s: %v", intExt, momentName, err)
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
	}

	log.Printf("proyecto inicializado completo: %s", project.ID)
	writeJSON(w, http.StatusCreated, project)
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
