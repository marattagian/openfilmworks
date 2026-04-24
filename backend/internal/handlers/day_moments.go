package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfilmworks/backend/internal/db"
)

func (h *Handler) ListDayMoments(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	moments, err := h.q.ListDayMomentsByProject(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, moments)
}

func (h *Handler) CreateDayMoment(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		Name      string `json:"name"`
		IsDefault bool   `json:"is_default"`
		SortOrder int64  `json:"sort_order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	moment, err := h.q.CreateDayMoment(r.Context(), db.CreateDayMomentParams{
		ID:        uuid.NewString(),
		ProjectID: projectID,
		Name:      body.Name,
		IsDefault: body.IsDefault,
		SortOrder: body.SortOrder,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, moment)
}

func (h *Handler) DeleteDayMoment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "momentId")
	if err := h.q.DeleteDayMoment(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
