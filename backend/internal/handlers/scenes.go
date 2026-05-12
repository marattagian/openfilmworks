package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfilmworks/backend/internal/db"
)

func (h *Handler) ListScenes(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	scenes, err := h.q.ListScenesByProject(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if scenes == nil { scenes = []db.Scene{} }
	writeJSON(w, http.StatusOK, scenes)
}

func (h *Handler) ListScenesWithDetails(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	scenes, err := h.q.ListScenesWithDetailsByProject(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if scenes == nil { scenes = []db.ListScenesWithDetailsByProjectRow{} }
	writeJSON(w, http.StatusOK, scenes)
}

func (h *Handler) CreateScene(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		SetID       string  `json:"set_id"`
		SceneNumber string  `json:"scene_number"`
		DayMomentID *string `json:"day_moment_id"`
		Pages       float64 `json:"pages"`
		Synopsis    *string `json:"synopsis"`
		Flags       string  `json:"flags"`
		ScriptOrder int64   `json:"script_order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	if body.Flags == "" {
		body.Flags = "{}"
	}
	// Calcular script_order como max + 1
	if body.ScriptOrder == 0 {
		existing, _ := h.q.ListScenesByProject(r.Context(), projectID)
		body.ScriptOrder = int64(len(existing) + 1)
	}
	scene, err := h.q.CreateScene(r.Context(), db.CreateSceneParams{
		ID:          uuid.NewString(),
		ProjectID:   projectID,
		SetID:       body.SetID,
		SceneNumber: body.SceneNumber,
		DayMomentID: body.DayMomentID,
		Pages:       body.Pages,
		Synopsis:    body.Synopsis,
		Flags:       body.Flags,
		ScriptOrder: body.ScriptOrder,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, scene)
}

func (h *Handler) UpdateScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "sceneId")
	var body struct {
		SetID       string  `json:"set_id"`
		SceneNumber string  `json:"scene_number"`
		DayMomentID *string `json:"day_moment_id"`
		Pages       float64 `json:"pages"`
		Synopsis    *string `json:"synopsis"`
		Flags       string  `json:"flags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	scene, err := h.q.UpdateScene(r.Context(), db.UpdateSceneParams{
		ID:          id,
		SetID:       body.SetID,
		SceneNumber: body.SceneNumber,
		DayMomentID: body.DayMomentID,
		Pages:       body.Pages,
		Synopsis:    body.Synopsis,
		Flags:       body.Flags,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, scene)
}

func (h *Handler) DeleteScene(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "sceneId")
	if err := h.q.DeleteScene(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateSceneOrder(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "sceneId")
	var body struct {
		ScriptOrder int64 `json:"script_order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	if err := h.q.UpdateSceneOrder(r.Context(), db.UpdateSceneOrderParams{
		ID:          id,
		ScriptOrder: body.ScriptOrder,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
