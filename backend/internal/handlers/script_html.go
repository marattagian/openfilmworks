package handlers

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
	"net/http"
)

func (h *Handler) GetScriptHTML(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	file, err := h.q.GetScriptFile(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, "no hay guión importado")
		return
	}

	if file.Format == "pdf" {
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("X-Script-Format", "pdf")
		w.WriteHeader(http.StatusOK)
		w.Write(file.Content)
		return
	}

	var html string
	if file.Format == "fdx" {
		html = fdxToHTML(file.Content)
	} else {
		html = fountainToHTML(file.Content)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Script-Format", file.Format)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

func fdxToHTML(content []byte) string {
	var root FDXRoot
	if err := xml.Unmarshal(content, &root); err != nil {
		return "<p>Error al procesar el guión</p>"
	}

	var sb strings.Builder
	sceneIndex := 0
	inTitlePage := false

	// Detectamos si hay una sección de título al inicio
	// El FDX puede tener un bloque Title Page separado
	var walk func(blocks []FDXBlock)
	walk = func(blocks []FDXBlock) {
		for _, b := range blocks {
			// Saltamos secciones de título
			if strings.ToUpper(b.XMLName.Local) == "TITLEPAGE" {
				inTitlePage = true
				walk(b.Inner)
				inTitlePage = false
				continue
			}
			if inTitlePage {
				walk(b.Inner)
				continue
			}

			t := strings.ToUpper(b.Type)
			text := ""
			for _, tx := range b.Texts {
				text += tx.Value
			}
			text = strings.TrimSpace(text)

			// Saltamos bloques que parecen portada al final
			// (título del guión, "Escrito por", nombre del autor)
			// Heurística: después de la última escena, bloques de acción
			// muy cortos sin puntuación son parte de la portada
			if t == "ACTION" && sceneIndex > 0 {
				words := strings.Fields(text)
				if len(words) <= 5 && !strings.ContainsAny(text, ".?,;:") {
					walk(b.Inner)
					continue
				}
			}

			if text == "" && t != "SCENE HEADING" {
				walk(b.Inner)
				continue
			}

			switch t {
			case "SCENE HEADING":
				sceneIndex++
				// Incluimos el número de escena en el encabezado
				sb.WriteString(fmt.Sprintf(
					`<p class="scene-heading" id="scene-%d" data-scene-index="%d"><span class="scene-num">%d</span>%s</p>`,
					sceneIndex, sceneIndex, sceneIndex, escapeHTML(text),
				))
			case "ACTION":
				sb.WriteString(fmt.Sprintf(`<p class="action">%s</p>`, escapeHTML(text)))
			case "CHARACTER":
				sb.WriteString(fmt.Sprintf(`<p class="character">%s</p>`, escapeHTML(text)))
			case "DIALOGUE":
				sb.WriteString(fmt.Sprintf(`<p class="dialogue">%s</p>`, escapeHTML(text)))
			case "PARENTHETICAL":
				sb.WriteString(fmt.Sprintf(`<p class="parenthetical">%s</p>`, escapeHTML(text)))
			case "TRANSITION":
				sb.WriteString(fmt.Sprintf(`<p class="transition">%s</p>`, escapeHTML(text)))
			default:
				if text != "" {
					sb.WriteString(fmt.Sprintf(`<p class="action">%s</p>`, escapeHTML(text)))
				}
			}
			walk(b.Inner)
		}
	}
	walk(root.Content)

	return sb.String()
}

func fountainToHTML(content []byte) string {
	lines := strings.Split(string(content), "\n")
	var sb strings.Builder
	sceneRe := regexp.MustCompile(`(?i)^(INT\.?/EXT\.?|INT\.?|EXT\.?|I/E)\s*[\.\-–]`)
	charRe := regexp.MustCompile(`^[A-Z][A-Z\s\(\)]+$`)
	transRe := regexp.MustCompile(`(?i)^(FADE|CUT|DISSOLVE|SMASH)`)
	sceneIndex := 0
	prevBlank := true
	inDialogue := false
	inTitleSection := true // Fountain puede empezar con metadatos de título

	for _, raw := range lines {
		line := strings.TrimRight(raw, " \t")
		trimmed := strings.TrimSpace(line)

		// El bloque de título en Fountain termina con una línea en blanco
		// seguida de contenido que no es clave:valor
		if inTitleSection {
			if trimmed == "" {
				inTitleSection = false
			} else if strings.Contains(trimmed, ":") {
				prevBlank = false
				continue // saltamos metadatos de título
			} else {
				inTitleSection = false
			}
		}

		if trimmed == "" {
			if inDialogue { inDialogue = false }
			prevBlank = true
			continue
		}

		isHeading := strings.HasPrefix(trimmed, ".") || sceneRe.MatchString(trimmed)
		if isHeading {
			heading := trimmed
			if strings.HasPrefix(heading, ".") { heading = heading[1:] }
			sceneIndex++
			sb.WriteString(fmt.Sprintf(
				`<p class="scene-heading" id="scene-%d" data-scene-index="%d"><span class="scene-num">%d</span>%s</p>`,
				sceneIndex, sceneIndex, sceneIndex, escapeHTML(strings.ToUpper(heading)),
			))
			prevBlank = false
			inDialogue = false
			continue
		}

		if transRe.MatchString(trimmed) && strings.HasSuffix(trimmed, ":") {
			sb.WriteString(fmt.Sprintf(`<p class="transition">%s</p>`, escapeHTML(trimmed)))
			prevBlank = false
			continue
		}

		if prevBlank && charRe.MatchString(trimmed) && !strings.HasPrefix(trimmed, "INT") && !strings.HasPrefix(trimmed, "EXT") {
			sb.WriteString(fmt.Sprintf(`<p class="character">%s</p>`, escapeHTML(trimmed)))
			inDialogue = true
			prevBlank = false
			continue
		}

		if inDialogue && strings.HasPrefix(trimmed, "(") && strings.HasSuffix(trimmed, ")") {
			sb.WriteString(fmt.Sprintf(`<p class="parenthetical">%s</p>`, escapeHTML(trimmed)))
			prevBlank = false
			continue
		}

		if inDialogue {
			sb.WriteString(fmt.Sprintf(`<p class="dialogue">%s</p>`, escapeHTML(trimmed)))
			prevBlank = false
			continue
		}

		sb.WriteString(fmt.Sprintf(`<p class="action">%s</p>`, escapeHTML(trimmed)))
		prevBlank = false
	}

	return sb.String()
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}
