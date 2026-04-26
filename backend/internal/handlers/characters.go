package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ListCharacters(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	characters, err := h.q.ListCharactersByProject(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, characters)
}
