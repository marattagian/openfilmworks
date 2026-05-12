package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/openfilmworks/backend/internal/db"
	"github.com/openfilmworks/backend/internal/handlers"

	_ "modernc.org/sqlite"
)

func main() {
	conn, err := sql.Open("sqlite", "./openfilmworks.db")
	if err != nil {
		log.Fatal("error abriendo db:", err)
	}
	defer conn.Close()

	conn.SetMaxOpenConns(1)

	if err := runMigrations(conn); err != nil {
		log.Fatal("error en migraciones:", err)
	}

	queries := db.New(conn)
	h := handlers.New(queries)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"tauri://localhost", "http://localhost:*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Content-Type"},
		ExposedHeaders: []string{"X-Script-Format", "X-Filename", "X-Format"},
	}))

	r.Route("/api", func(r chi.Router) {
		r.Get("/projects", h.ListProjects)
		r.Post("/projects", h.CreateProject)

		r.Route("/projects/{id}", func(r chi.Router) {
			r.Get("/", h.GetProject)
			r.Put("/", h.UpdateProject)
			r.Delete("/", h.DeleteProject)

			r.Get("/scenes", h.ListScenes)
			r.Get("/scenes/details", h.ListScenesWithDetails)
			r.Post("/scenes", h.CreateScene)
			r.Put("/scenes/{sceneId}", h.UpdateScene)
			r.Patch("/scenes/{sceneId}/order", h.UpdateSceneOrder)
			r.Delete("/scenes/{sceneId}", h.DeleteScene)

			r.Get("/sets", h.ListSets)
			r.Post("/sets", h.CreateSet)
			r.Delete("/sets/{setId}", h.DeleteSet)

			r.Get("/day-moments", h.ListDayMoments)
			r.Post("/day-moments", h.CreateDayMoment)
			r.Delete("/day-moments/{momentId}", h.DeleteDayMoment)

			r.Get("/strip-colors", h.ListStripColors)
			r.Post("/strip-colors", h.UpsertStripColor)

			r.Get("/characters", h.ListCharacters)

			r.Get("/locations", h.ListLocations)
			r.Post("/locations", h.CreateLocation)
			r.Delete("/locations/{locationId}", h.DeleteLocation)
			r.Get("/categories", h.ListCategories)
			r.Post("/categories", h.CreateCategory)
			r.Put("/categories/{categoryId}", h.UpdateCategory)
			r.Delete("/categories/{categoryId}", h.DeleteCategory)
			r.Get("/elements", h.ListElements)
			r.Post("/elements", h.CreateElement)
			r.Put("/elements/{elementId}", h.UpdateElement)
			r.Delete("/elements/{elementId}", h.DeleteElement)
			r.Get("/scenes/{sceneId}/breakdown", h.GetSceneDetails)
				r.Get("/scenes/{sceneId}/characters", h.ListSceneCharacters)
				r.Post("/scenes/{sceneId}/characters", h.AddSceneCharacter)
				r.Delete("/scenes/{sceneId}/characters/{characterId}", h.RemoveSceneCharacter)
			r.Get("/scenes/{sceneId}/elements", h.ListSceneElements)
			r.Post("/scenes/{sceneId}/elements", h.AddSceneElement)
			r.Delete("/scenes/{sceneId}/elements/{elementId}", h.RemoveSceneElement)
			r.Get("/script", h.GetScriptMeta)
			r.Get("/script/content", h.GetScriptContent)
			r.Get("/script/html", h.GetScriptHTML)
			r.Post("/script", h.ImportScript)
			r.Put("/script", h.ReimportScript)
		})
	})

	log.Println("servidor corriendo en :8765")
	http.ListenAndServe(":8765", r)
}

func runMigrations(conn *sql.DB) error {
	migrations := []string{
		"migrations/001_initial_schema.sql",
		"migrations/002_seed_categories.sql",
		"migrations/003_day_moments_strip_colors.sql",
		"migrations/004_script_files.sql",
	}
	for _, path := range migrations {
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if _, err := conn.Exec(string(content)); err != nil {
			log.Printf("migracion %s: %v (puede ser ok si ya existe)", path, err)
		}
	}
	return nil
}
