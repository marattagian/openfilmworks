package handlers

import (
	"encoding/xml"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"fmt"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfilmworks/backend/internal/db"
)

type FDXRoot struct {
	XMLName xml.Name   `xml:"FinalDraft"`
	Content []FDXBlock `xml:",any"`
}

type FDXBlock struct {
	XMLName xml.Name
	Type    string     `xml:"Type,attr"`
	Texts   []FDXText  `xml:"Text"`
	Inner   []FDXBlock `xml:",any"`
}

type FDXText struct {
	Value string `xml:",chardata"`
}

type ParsedScene struct {
	Number     string
	IntExt     string
	SetName    string
	DayMoment  string
	Characters []string
}

func (h *Handler) GetScriptMeta(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	meta, err := h.q.GetScriptFileMeta(r.Context(), projectID)
	if err != nil {
		writeJSON(w, http.StatusOK, nil)
		return
	}
	writeJSON(w, http.StatusOK, meta)
}

func (h *Handler) GetScriptContent(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	file, err := h.q.GetScriptFile(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, "no hay guión importado")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Filename", file.Filename)
	w.Header().Set("X-Format", file.Format)
	w.WriteHeader(http.StatusOK)
	w.Write(file.Content)
}

func (h *Handler) ImportScript(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "archivo demasiado grande")
		return
	}

	file, header, err := r.FormFile("script")
	if err != nil {
		writeError(w, http.StatusBadRequest, "archivo requerido")
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error leyendo archivo")
		return
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(header.Filename), "."))
	if ext != "fdx" && ext != "fountain" && ext != "pdf" {
		writeError(w, http.StatusBadRequest, "formato no soportado — usá .fdx, .fountain o .pdf")
		return
	}

	h.q.DeleteScriptFiles(r.Context(), projectID)

	saved, err := h.q.SaveScriptFile(r.Context(), db.SaveScriptFileParams{
		ID:        uuid.NewString(),
		ProjectID: projectID,
		Filename:  header.Filename,
		Format:    ext,
		Content:   content,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if ext == "pdf" {
		writeJSON(w, http.StatusCreated, map[string]any{
			"id":       saved.ID,
			"format":   ext,
			"filename": header.Filename,
			"scenes":   0,
		})
		return
	}

	var scenes []ParsedScene
	if ext == "fdx" {
		scenes, err = parseFDX(content)
	} else {
		scenes, err = parseFountain(content)
	}
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "error parseando el guión: "+err.Error())
		return
	}

	moments, _ := h.q.ListDayMomentsByProject(r.Context(), projectID)
	momentMap := map[string]string{}
	for _, m := range moments {
		momentMap[strings.ToUpper(m.Name)] = m.ID
	}

	setMap := map[string]string{}
	charMap := map[string]string{} // nombre normalizado -> id
	sceneCount := 0

	// Pre-cargamos personajes existentes
	existingChars, _ := h.q.ListCharactersByProject(r.Context(), projectID)
	for _, c := range existingChars {
		charMap[strings.ToUpper(c.Name)] = c.ID
	}

	for i, ps := range scenes {
		// Asignamos número automático si está vacío
		sceneNum := ps.Number
		if sceneNum == "" {
			sceneNum = fmt.Sprintf("%d", i+1)
		}

		setKey := ps.IntExt + "|" + ps.SetName
		setID, ok := setMap[setKey]
		if !ok {
			newSet, err := h.q.CreateSet(r.Context(), db.CreateSetParams{
				ID:        uuid.NewString(),
				ProjectID: projectID,
				Name:      ps.SetName,
				IntExt:    ps.IntExt,
			})
			if err != nil {
				continue
			}
			setID = newSet.ID
			setMap[setKey] = setID
		}

		var momentID *string
		if mid, ok := momentMap[strings.ToUpper(ps.DayMoment)]; ok {
			momentID = &mid
		}

		scene, err := h.q.CreateScene(r.Context(), db.CreateSceneParams{
			ID:          uuid.NewString(),
			ProjectID:   projectID,
			SetID:       setID,
			SceneNumber: sceneNum,
			DayMomentID: momentID,
			Pages:       0.125,
			Flags:       "{}",
			ScriptOrder: int64(i + 1),
		})
		if err != nil {
			continue
		}
		sceneCount++

		for _, charName := range ps.Characters {
			if charName == "" {
				continue
			}
			key := strings.ToUpper(charName)
			charID, exists := charMap[key]
			if !exists {
				newChar, err := h.q.CreateCharacter(r.Context(), db.CreateCharacterParams{
					ID:        uuid.NewString(),
					ProjectID: projectID,
					Name:      charName,
				})
				if err != nil {
					continue
				}
				charID = newChar.ID
				charMap[key] = charID
			}
			h.q.CreateSceneCharacter(r.Context(), db.CreateSceneCharacterParams{
				SceneID:     scene.ID,
				CharacterID: charID,
			})
		}
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":       saved.ID,
		"format":   ext,
		"filename": header.Filename,
		"scenes":   sceneCount,
	})
}

func parseFDX(content []byte) ([]ParsedScene, error) {
	var root FDXRoot
	if err := xml.Unmarshal(content, &root); err != nil {
		return nil, err
	}

	var scenes []ParsedScene
	var current *ParsedScene

	var walk func(blocks []FDXBlock)
	walk = func(blocks []FDXBlock) {
		for _, b := range blocks {
			t := strings.ToUpper(b.Type)
			text := ""
			for _, tx := range b.Texts {
				text += tx.Value
			}
			text = strings.TrimSpace(text)

			switch t {
			case "SCENE HEADING":
				if current != nil {
					scenes = append(scenes, *current)
				}
				parsed := parseSceneHeading(text)
				current = &parsed
			case "CHARACTER":
				if current != nil && text != "" {
					name := regexp.MustCompile(`\s*\(.*\)`).ReplaceAllString(text, "")
					name = strings.TrimSpace(name)
					if name != "" && !containsStr(current.Characters, name) {
						current.Characters = append(current.Characters, name)
					}
				}
			}
			walk(b.Inner)
		}
	}
	walk(root.Content)

	if current != nil {
		scenes = append(scenes, *current)
	}

	return scenes, nil
}

func parseFountain(content []byte) ([]ParsedScene, error) {
	lines := strings.Split(string(content), "\n")
	var scenes []ParsedScene
	var current *ParsedScene
	sceneRe := regexp.MustCompile(`(?i)^(INT\.?/EXT\.?|INT\.?|EXT\.?|I/E)\s*[\.\-–]\s*(.+?)(?:\s*[\.\-–]\s*(.+))?$`)
	charRe := regexp.MustCompile(`^[A-Z][A-Z\s]+(\(.*\))?$`)
	prevBlank := true

	for _, raw := range lines {
		line := strings.TrimSpace(raw)

		isHeading := false
		if strings.HasPrefix(line, ".") && len(line) > 1 {
			line = line[1:]
			isHeading = true
		} else if sceneRe.MatchString(line) {
			isHeading = true
		}

		if isHeading {
			if current != nil {
				scenes = append(scenes, *current)
			}
			parsed := parseSceneHeading(line)
			current = &parsed
			prevBlank = false
			continue
		}

		if current != nil && prevBlank && charRe.MatchString(line) && line != "" {
			name := regexp.MustCompile(`\s*\(.*\)`).ReplaceAllString(line, "")
			name = strings.TrimSpace(name)
			if name != "" && !containsStr(current.Characters, name) {
				current.Characters = append(current.Characters, name)
			}
		}

		prevBlank = line == ""
	}

	if current != nil {
		scenes = append(scenes, *current)
	}

	return scenes, nil
}

func parseSceneHeading(text string) ParsedScene {
	text = strings.ToUpper(strings.TrimSpace(text))

	sceneNum := ""
	numRe := regexp.MustCompile(`#(\w+)#\s*$`)
	if m := numRe.FindStringSubmatch(text); m != nil {
		sceneNum = m[1]
		text = strings.TrimSpace(numRe.ReplaceAllString(text, ""))
	}

	intExt := "INT"
	if strings.HasPrefix(text, "INT/EXT") || strings.HasPrefix(text, "INT./EXT") || strings.HasPrefix(text, "I/E") {
		intExt = "INT/EXT"
		text = regexp.MustCompile(`(?i)^(INT\.?/EXT\.?|I/E)\s*[\.\-–]\s*`).ReplaceAllString(text, "")
	} else if strings.HasPrefix(text, "EXT") {
		intExt = "EXT"
		text = regexp.MustCompile(`(?i)^EXT\.?\s*[\.\-–]\s*`).ReplaceAllString(text, "")
	} else {
		text = regexp.MustCompile(`(?i)^INT\.?\s*[\.\-–]\s*`).ReplaceAllString(text, "")
	}

	setName := text
	dayMoment := ""
	separators := regexp.MustCompile(`\s*[\.\-–]\s*`)
	parts := separators.Split(text, -1)
	if len(parts) >= 2 {
		setName = strings.Join(parts[:len(parts)-1], " - ")
		dayMoment = strings.TrimSpace(parts[len(parts)-1])
	}

	return ParsedScene{
		Number:    sceneNum,
		IntExt:    intExt,
		SetName:   strings.TrimSpace(setName),
		DayMoment: dayMoment,
	}
}

func containsStr(slice []string, s string) bool {
	for _, v := range slice {
		if strings.EqualFold(v, s) {
			return true
		}
	}
	return false
}

// importScriptForProject es la lógica de importación reutilizable
// usada tanto por ImportScript como por CreateProject con guión
func (h *Handler) importScriptForProject(r *http.Request, projectID string, file interface{ Read([]byte) (int, error) }, filename string, ext string) map[string]any {
	import_io := file.(interface{ Read([]byte) (int, error) })
	content, err := readAll(import_io)
	if err != nil {
		return nil
	}

	h.q.DeleteScriptFiles(r.Context(), projectID)

	saved, err := h.q.SaveScriptFile(r.Context(), db.SaveScriptFileParams{
		ID:        uuid.NewString(),
		ProjectID: projectID,
		Filename:  filename,
		Format:    ext,
		Content:   content,
	})
	if err != nil {
		return nil
	}

	if ext == "pdf" {
		return map[string]any{"id": saved.ID, "format": ext, "scenes": 0}
	}

	var scenes []ParsedScene
	if ext == "fdx" {
		scenes, err = parseFDX(content)
	} else {
		scenes, err = parseFountain(content)
	}
	if err != nil {
		return nil
	}

	existingMoments, _ := h.q.ListDayMomentsByProject(r.Context(), projectID)
	momentMap := map[string]string{}
	maxSortOrder := int64(len(existingMoments))
	for _, m := range existingMoments {
		momentMap[strings.ToUpper(m.Name)] = m.ID
		if m.SortOrder > maxSortOrder {
			maxSortOrder = m.SortOrder
		}
	}

	setMap := map[string]string{}
	charMap := map[string]string{}
	sceneCount := 0

	existingChars, _ := h.q.ListCharactersByProject(r.Context(), projectID)
	for _, c := range existingChars {
		charMap[strings.ToUpper(c.Name)] = c.ID
	}

	for i, ps := range scenes {
		sceneNum := ps.Number
		if sceneNum == "" {
			sceneNum = fmt.Sprintf("%d", i+1)
		}

		setKey := ps.IntExt + "|" + ps.SetName
		setID, ok := setMap[setKey]
		if !ok {
			newSet, err := h.q.CreateSet(r.Context(), db.CreateSetParams{
				ID:        uuid.NewString(),
				ProjectID: projectID,
				Name:      ps.SetName,
				IntExt:    ps.IntExt,
			})
			if err != nil {
				continue
			}
			setID = newSet.ID
			setMap[setKey] = setID
		}

		var momentID *string
		if ps.DayMoment != "" {
			key := strings.ToUpper(ps.DayMoment)
			mid, exists := momentMap[key]
			if !exists {
				maxSortOrder++
				newMoment, err := h.q.CreateDayMoment(r.Context(), db.CreateDayMomentParams{
					ID:        uuid.NewString(),
					ProjectID: projectID,
					Name:      strings.ToUpper(ps.DayMoment),
					IsDefault: false,
					SortOrder: maxSortOrder,
				})
				if err == nil {
					mid = newMoment.ID
					momentMap[key] = mid
				}
			}
			if mid != "" {
				momentID = &mid
			}
		}

		scene, err := h.q.CreateScene(r.Context(), db.CreateSceneParams{
			ID:          uuid.NewString(),
			ProjectID:   projectID,
			SetID:       setID,
			SceneNumber: sceneNum,
			DayMomentID: momentID,
			Pages:       0.125,
			Flags:       "{}",
			ScriptOrder: int64(i + 1),
		})
		if err != nil {
			continue
		}
		sceneCount++

		for _, charName := range ps.Characters {
			if charName == "" {
				continue
			}
			key := strings.ToUpper(charName)
			charID, exists := charMap[key]
			if !exists {
				newChar, err := h.q.CreateCharacter(r.Context(), db.CreateCharacterParams{
					ID:        uuid.NewString(),
					ProjectID: projectID,
					Name:      charName,
				})
				if err != nil {
					continue
				}
				charID = newChar.ID
				charMap[key] = charID
			}
			h.q.CreateSceneCharacter(r.Context(), db.CreateSceneCharacterParams{
				SceneID:     scene.ID,
				CharacterID: charID,
			})
		}
	}

	return map[string]any{"id": saved.ID, "format": ext, "scenes": sceneCount}
}

func readAll(r interface{ Read([]byte) (int, error) }) ([]byte, error) {
	return io.ReadAll(r.(io.Reader))
}

func (h *Handler) ReimportScript(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "archivo demasiado grande")
		return
	}

	file, header, err := r.FormFile("script")
	if err != nil {
		writeError(w, http.StatusBadRequest, "archivo requerido")
		return
	}
	defer file.Close()

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(header.Filename), "."))
	if ext != "fdx" && ext != "fountain" && ext != "pdf" {
		writeError(w, http.StatusBadRequest, "formato no soportado")
		return
	}

	replaceMoments := r.FormValue("replace_moments") == "true"

	if replaceMoments {
		// Eliminamos momentos no default y sus strip colors asociados
		existing, _ := h.q.ListDayMomentsByProject(r.Context(), projectID)
		for _, m := range existing {
			h.q.DeleteDayMoment(r.Context(), m.ID)
		}
	}

	result := h.importScriptForProject(r, projectID, file, header.Filename, ext)
	if result == nil {
		writeError(w, http.StatusInternalServerError, "error importando guión")
		return
	}

	// Creamos strip colors para los momentos nuevos
	moments, _ := h.q.ListDayMomentsByProject(r.Context(), projectID)
	for _, m := range moments {
		for _, intExt := range []string{"INT", "EXT", "INT/EXT"} {
			h.q.UpsertStripColor(r.Context(), db.UpsertStripColorParams{
				ID:          uuid.NewString(),
				ProjectID:   projectID,
				IntExt:      intExt,
				DayMomentID: m.ID,
				Color:       defaultColorForIntExt(intExt),
			})
		}
	}

	result["filename"] = header.Filename
	writeJSON(w, http.StatusOK, result)
}

