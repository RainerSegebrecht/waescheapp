package main

import (
	"log"
	"net/http"
	"os"
	"waescheapp/internal/db"
	"waescheapp/internal/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	db.Init()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
	}))

	// Public API
	r.Get("/api/status", handlers.GetStatus)
	r.Post("/api/auth/register", handlers.Register)
	r.Post("/api/auth/login", handlers.Login)

	// Protected API
	r.Group(func(r chi.Router) {
		r.Use(handlers.AuthMiddleware)
		r.Post("/api/laundry/new", handlers.NewLaundry)
		r.Post("/api/laundry/done", handlers.MarkDone)
	})

	// Serve React build (SPA fallback)
	staticDir := "./static"
	if _, err := os.Stat(staticDir); err == nil {
		fs := http.FileServer(http.Dir(staticDir))
		r.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			// SPA fallback: serve index.html for unknown routes
			if _, err := os.Stat(staticDir + req.URL.Path); os.IsNotExist(err) {
				http.ServeFile(w, req, staticDir+"/index.html")
				return
			}
			fs.ServeHTTP(w, req)
		}))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server läuft auf :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
