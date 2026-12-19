package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Nika-commits/web-server/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const (
	PORT           string = ":8080"
	EnvDatabaseURL string = "DB_URL"
	EnvPlatform    string = "PLATFORM"
)

var ProfaneWords = map[string]struct{}{
	"kerfuffle": {},
	"sharbert":  {},
	"fornax":    {},
}

type apiConfig struct {
	FileServerHits atomic.Int32
	db             *database.Queries
	Platform       string
}

type ValidationResponse struct {
	Error       string `json:"error,omitempty"`
	Valid       bool   `json:"valid"`
	CleanedBody string `json:"cleaned_body,omitempty"`
}

type HandlerFunc func(http.ResponseWriter, *http.Request)

func main() {
	godotenv.Load()
	dbUrl := os.Getenv(EnvDatabaseURL)
	platform := os.Getenv(EnvPlatform)
	db, err := sql.Open("postgres", dbUrl)

	dbQueries := database.New(db)
	apiCfg := apiConfig{
		db:       dbQueries,
		Platform: platform,
	}

	if err != nil {
		log.Fatal("Cannot connect to db", err)
	}
	mux := http.NewServeMux()
	files := http.FileServer(http.Dir("."))

	mux.Handle("/app", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(files)))
	mux.Handle("/app/assets/", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(files)))
	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("POST /api/validate_chirp", chirpValidatorHandler)

	mux.HandleFunc("GET /admin/metrics", apiCfg.metricsHandler)
	mux.HandleFunc("POST /admin/reset", apiCfg.reset)

	mux.HandleFunc("POST /api/users", apiCfg.CreateUser)

	log.Printf("Starting server on port %s\n", PORT)

	server := http.Server{
		Addr:    PORT,
		Handler: mux,
	}

	log.Fatal(server.ListenAndServe())
}

func chirpValidatorHandler(w http.ResponseWriter, req *http.Request) {
	type ReqBody struct {
		Body string `json:"body,omitempty"`
	}

	body := ReqBody{}
	res := ValidationResponse{Valid: true}
	status := http.StatusOK

	deocdedMsg := json.NewDecoder(req.Body)
	err := deocdedMsg.Decode(&body)
	if err != nil {
		res.Valid = false
		res.Error = "Something went wrong"
		status = http.StatusBadRequest
	}

	strArray := strings.Split(body.Body, " ")
	for i, w := range strArray {
		if _, exists := ProfaneWords[strings.ToLower(w)]; exists {
			strArray[i] = "****"
		}
	}

	res.CleanedBody = strings.Join(strArray, " ")
	if strings.TrimSpace(res.CleanedBody) == "" {
		res.Error = "Invalid or empty chirp"
		res.Valid = false
		res.CleanedBody = ""
		status = http.StatusBadRequest
	}

	if len(res.CleanedBody) > 140 {
		res.Error = "Chirp is too long"
		res.Valid = false
		res.CleanedBody = ""
		status = http.StatusBadRequest
	}

	encodedRes, err := json.Marshal(res)
	if err != nil {
		res.Error = "Something went wrong"
		res.Valid = false
		res.CleanedBody = ""
		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(encodedRes)
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, req *http.Request) {
	count := cfg.FileServerHits.Load()

	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	html := fmt.Sprintf(`
		<html>
	  <body>
	    <h1>Welcome, Chirpy Admin</h1>
	    <p>Chirpy has been visited %d times!</p>
	  </body>
		</html>
		`, count)

	w.Write([]byte(html))
}

func healthHandler(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (cfg *apiConfig) reset(w http.ResponseWriter, req *http.Request) {
	if cfg.Platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	err := cfg.db.DeleteUsers(req.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.FileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

type CreateUserRequest struct {
	Email string `json:"email,omitempty"`
}

type ErrorResponse struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

type CreateUserResponse struct {
	UserId    string    `json:"user_id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (cfg *apiConfig) CreateUser(w http.ResponseWriter, req *http.Request) {
	var body CreateUserRequest

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body.Email == "" {
		res := ErrorResponse{
			Title:  "Validation Error",
			Detail: "Failed to validate the email",
		}
		EncodeAndRespond(w, res, http.StatusBadRequest)
		return
	}

	user, err := cfg.db.CreateUser(req.Context(), body.Email)
	if err != nil {
		res := ErrorResponse{
			Title:  "User Creation Failed",
			Detail: "Failed to create user.",
		}
		EncodeAndRespond(w, res, http.StatusInternalServerError)
		return
	}

	res := CreateUserResponse{
		UserId:    user.ID.String(),
		Email:     user.Email,
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		UpdatedAt: time.Now().UTC().Truncate(time.Second),
	}

	EncodeAndRespond(w, res, http.StatusCreated)
}

func EncodeAndRespond(w http.ResponseWriter, payload any, code int) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Unexpected Error Occured", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(encoded)
}
