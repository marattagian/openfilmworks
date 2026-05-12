package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfilmworks/backend/internal/db"
)

// --- Categories ---

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	cats, err := h.q.ListCategoriesByProject(r.Context(), projectID)
	if err != nil || cats == nil {
		writeJSON(w, http.StatusOK, []db.ElementCategory{})
		return
	}
	writeJSON(w, http.StatusOK, cats)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "nombre requerido")
		return
	}
	if body.Color == "" {
		body.Color = "#888888"
	}
	cat, err := h.q.CreateCategory(r.Context(), db.CreateCategoryParams{
		ID:        uuid.NewString(),
		ProjectID: projectID,
		Name:      body.Name,
		Color:     body.Color,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, cat)
}

func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	categoryID := chi.URLParam(r, "categoryId")
	var body struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	cat, err := h.q.UpdateCategory(r.Context(), db.UpdateCategoryParams{
		ID:    categoryID,
		Name:  body.Name,
		Color: body.Color,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	categoryID := chi.URLParam(r, "categoryId")
	if err := h.q.DeleteCategory(r.Context(), categoryID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Elements ---

func (h *Handler) ListElements(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	elems, err := h.q.ListElementsByProject(r.Context(), projectID)
	if err != nil || elems == nil {
		writeJSON(w, http.StatusOK, []db.Element{})
		return
	}
	writeJSON(w, http.StatusOK, elems)
}

func (h *Handler) CreateElement(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		CategoryID string  `json:"category_id"`
		Name       string  `json:"name"`
		Notes      *string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	if body.Name == "" || body.CategoryID == "" {
		writeError(w, http.StatusBadRequest, "nombre y categoría requeridos")
		return
	}
	elem, err := h.q.CreateElement(r.Context(), db.CreateElementParams{
		ID:         uuid.NewString(),
		ProjectID:  projectID,
		CategoryID: body.CategoryID,
		Name:       body.Name,
		Notes:      body.Notes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, elem)
}

func (h *Handler) UpdateElement(w http.ResponseWriter, r *http.Request) {
	elementID := chi.URLParam(r, "elementId")
	var body struct {
		Name       string  `json:"name"`
		CategoryID string  `json:"category_id"`
		Notes      *string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	elem, err := h.q.UpdateElement(r.Context(), db.UpdateElementParams{
		ID:         elementID,
		Name:       body.Name,
		CategoryID: body.CategoryID,
		Notes:      body.Notes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, elem)
}

func (h *Handler) DeleteElement(w http.ResponseWriter, r *http.Request) {
	elementID := chi.URLParam(r, "elementId")
	if err := h.q.DeleteElement(r.Context(), elementID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Scene Elements ---

func (h *Handler) ListSceneElements(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "sceneId")
	elems, err := h.q.ListSceneElements(r.Context(), sceneID)
	if err != nil || elems == nil {
		writeJSON(w, http.StatusOK, []db.ListSceneElementsRow{})
		return
	}
	writeJSON(w, http.StatusOK, elems)
}

func (h *Handler) AddSceneElement(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "sceneId")
	var body struct {
		ElementID string  `json:"element_id"`
		Notes     *string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body inválido")
		return
	}
	if body.ElementID == "" {
		writeError(w, http.StatusBadRequest, "element_id requerido")
		return
	}
	err := h.q.AddSceneElement(r.Context(), db.AddSceneElementParams{
		SceneID:   sceneID,
		ElementID: body.ElementID,
		Notes:     body.Notes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RemoveSceneElement(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "sceneId")
	elementID := chi.URLParam(r, "elementId")
	if err := h.q.RemoveSceneElement(r.Context(), db.RemoveSceneElementParams{
		SceneID:   sceneID,
		ElementID: elementID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Scene Details (para breakdown) ---

func (h *Handler) GetSceneDetails(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "sceneId")
	scene, err := h.q.GetSceneWithDetails(r.Context(), sceneID)
	if err != nil {
		writeError(w, http.StatusNotFound, "escena no encontrada")
		return
	}
	writeJSON(w, http.StatusOK, scene)
}
