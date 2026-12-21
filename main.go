package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/Nika-commits/web-server/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const (
	PORT           string = ":8080"
	EnvDatabaseURL string = "DB_URL"
	EnvPlatform    string = "PLATFORM"
	EnvSecret      string = "SECRET"
	EnvPolkaKey    string = "POLKA_KEY"
)

type apiConfig struct {
	FileServerHits atomic.Int32
	db             *database.Queries
	Platform       string
	Secret         string
	PolkaKey       string
}

type ErrorResponse struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

func main() {
	godotenv.Load()
	dbUrl := os.Getenv(EnvDatabaseURL)
	platform := os.Getenv(EnvPlatform)
	secret := os.Getenv(EnvSecret)
	polkaKey := os.Getenv(EnvPolkaKey)
	db, err := sql.Open("postgres", dbUrl)

	dbQueries := database.New(db)
	apiCfg := apiConfig{
		db:       dbQueries,
		Platform: platform,
		Secret:   secret,
		PolkaKey: polkaKey,
	}

	if err != nil {
		log.Fatal("Cannot connect to db", err)
	}
	mux := http.NewServeMux()
	files := http.FileServer(http.Dir("."))

	mux.Handle("/app", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(files)))
	mux.Handle("/app/assets/", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(files)))
	mux.HandleFunc("GET /api/healthz", healthHandler)

	mux.HandleFunc("GET /admin/metrics", apiCfg.metricsHandler)
	mux.HandleFunc("POST /admin/reset", apiCfg.reset)

	mux.HandleFunc("POST /api/users", apiCfg.CreateUser)
	mux.HandleFunc("PUT /api/users", apiCfg.UpdateUserHandler)

	mux.HandleFunc("POST /api/login", apiCfg.loginHandler)
	mux.HandleFunc("POST /api/refresh", apiCfg.refreshTokenHandler)
	mux.HandleFunc("POST /api/revoke", apiCfg.revokeAccessTokenHandler)

	mux.HandleFunc("POST /api/chirps", apiCfg.postChirpHandler)
	mux.HandleFunc("GET /api/chirps", apiCfg.getAllChipsHandler)
	mux.HandleFunc("GET /api/chirps/{chirpId}", apiCfg.getChirpHandler)
	mux.HandleFunc("DELETE /api/chirps/{chirpId}", apiCfg.deleteChirpHandler)

	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.UpgradeUserToRedHandler)

	log.Printf("Starting server on port %s\n", PORT)

	server := http.Server{
		Addr:    PORT,
		Handler: mux,
	}

	log.Fatal(server.ListenAndServe())
}
