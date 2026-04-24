package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfilmworks/backend/internal/db"
)

func (h *Handler) ListStripColors(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	colors, err := h.q.ListStripColorsWithMomentsByProject(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, colors)
}

func (h *Handler) UpsertStripColor(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		IntExt      string `json:"int_ext"`
		DayMomentID string `json:"day_moment_id"`
		Color       string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	color, err := h.q.UpsertStripColor(r.Context(), db.UpsertStripColorParams{
		ID:          uuid.NewString(),
		ProjectID:   projectID,
		IntExt:      body.IntExt,
		DayMomentID: body.DayMomentID,
		Color:       body.Color,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, color)
}
