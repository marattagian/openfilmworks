package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/openfilmworks/backend/internal/db"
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

func (h *Handler) ListSceneCharacters(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "sceneId")
	chars, err := h.q.ListCharactersByScene(r.Context(), sceneID)
	if err != nil || chars == nil {
		writeJSON(w, http.StatusOK, []db.Character{})
		return
	}
	writeJSON(w, http.StatusOK, chars)
}

func (h *Handler) AddSceneCharacter(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "sceneId")
	var body struct {
		CharacterID string `json:"character_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	if err := h.q.CreateSceneCharacter(r.Context(), db.CreateSceneCharacterParams{
		SceneID:     sceneID,
		CharacterID: body.CharacterID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RemoveSceneCharacter(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "sceneId")
	characterID := chi.URLParam(r, "characterId")
	if err := h.q.DeleteSceneCharacter(r.Context(), db.DeleteSceneCharacterParams{
		SceneID:     sceneID,
		CharacterID: characterID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
