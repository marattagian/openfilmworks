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
	}))

	r.Route("/api", func(r chi.Router) {
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", h.ListProjects)
			r.Post("/", h.CreateProject)
			r.Get("/{id}", h.GetProject)
			r.Put("/{id}", h.UpdateProject)
			r.Delete("/{id}", h.DeleteProject)
		})
	})

	log.Println("servidor corriendo en :8765")
	http.ListenAndServe(":8765", r)
}

func runMigrations(conn *sql.DB) error {
	migrations := []string{
		"migrations/001_initial_schema.sql",
		"migrations/002_seed_categories.sql",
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
