package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfilmworks/backend/internal/db"
)

func (h *Handler) ListLocations(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	locations, err := h.q.ListLocationsByProject(r.Context(), projectID)
	if err != nil || locations == nil {
		writeJSON(w, http.StatusOK, []db.Location{})
		return
	}
	writeJSON(w, http.StatusOK, locations)
}

func (h *Handler) CreateLocation(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		Name    string  `json:"name"`
		Address *string `json:"address"`
		Notes   *string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "nombre requerido")
		return
	}
	loc, err := h.q.CreateLocation(r.Context(), db.CreateLocationParams{
		ID:        uuid.NewString(),
		ProjectID: projectID,
		Name:      body.Name,
		Address:   body.Address,
		Notes:     body.Notes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, loc)
}

func (h *Handler) DeleteLocation(w http.ResponseWriter, r *http.Request) {
	locationID := chi.URLParam(r, "locationId")
	if err := h.q.DeleteLocation(r.Context(), locationID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
