package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"my-jakarta-svc/internal/db"
	"my-jakarta-svc/internal/handlers"
)

func main() {
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb+srv://***:***@***/?appName=***"
	}

	client, err := db.Connect(mongoURI)
	if err != nil {
		log.Fatalf("mongodb connect: %v", err)
	}
	log.Println("connected to MongoDB Atlas")

	database := client.Database("visit_jakarta")

	_, filename, _, _ := runtime.Caller(0)
	projectRoot := filepath.Join(filepath.Dir(filename), "..", "..")
	dataDir := filepath.Join(projectRoot, "data")

	mapHandler := handlers.NewMapHandler(dataDir)
	portalHandler := handlers.NewPortalHandler(database)
	landmarkHandler := handlers.NewLandmarkHandler(database)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173"},
		AllowedMethods:   []string{"GET", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/api/v1/stories", portalHandler.GetStories)
	r.Get("/api/v1/destinations", portalHandler.GetDestinations)
	r.Get("/api/v1/map/boundaries", mapHandler.GetBoundaries)
	r.Get("/api/v1/map/landmarks", landmarkHandler.GetLandmarksGeoJSON)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	log.Println("my-jakarta-svc listening on :9090")
	if err := http.ListenAndServe(":9090", r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
