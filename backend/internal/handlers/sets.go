package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfilmworks/backend/internal/db"
)

func (h *Handler) ListSets(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	sets, err := h.q.ListSetsByProject(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sets)
}

func (h *Handler) CreateSet(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		LocationID *string `json:"location_id"`
		Name       string  `json:"name"`
		IntExt     string  `json:"int_ext"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	set, err := h.q.CreateSet(r.Context(), db.CreateSetParams{
		ID:         uuid.NewString(),
		ProjectID:  projectID,
		LocationID: body.LocationID,
		Name:       body.Name,
		IntExt:     body.IntExt,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, set)
}

func (h *Handler) DeleteSet(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "setId")
	if err := h.q.DeleteSet(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateSet(w http.ResponseWriter, r *http.Request) {
	setID := chi.URLParam(r, "setId")
	var body struct {
		LocationID *string `json:"location_id"`
		Name       string  `json:"name"`
		IntExt     string  `json:"int_ext"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	set, err := h.q.UpdateSet(r.Context(), db.UpdateSetParams{
		ID:         setID,
		LocationID: body.LocationID,
		Name:       body.Name,
		IntExt:     body.IntExt,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, set)
}
