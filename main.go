package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
)

const (
	PORT string = ":8080"
)

var ProfaneWords = map[string]struct{}{
	"kerfuffle": {},
	"sharbert":  {},
	"fornax":    {},
}

type apiConfig struct {
	FileServerHits atomic.Int32
}

type ValidationResponse struct {
	Error       string `json:"error,omitempty"`
	Valid       bool   `json:"valid"`
	CleanedBody string `json:"cleaned_body,omitempty"`
}

type HandlerFunc func(http.ResponseWriter, *http.Request)

func main() {
	mux := http.NewServeMux()
	files := http.FileServer(http.Dir("."))
	apiCfg := apiConfig{}

	mux.Handle("/app", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(files)))
	mux.Handle("/app/assets/", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(files)))
	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("POST /api/validate_chirp", chirpValidatorHandler)

	mux.HandleFunc("GET /admin/metrics", apiCfg.metricsHandler)
	mux.HandleFunc("POST /admin/reset", apiCfg.reset)

	log.Printf("Serving files from %s on port: %s\n", http.Dir("."), PORT)

	s := http.Server{
		Addr:    PORT,
		Handler: mux,
	}
	log.Fatal(s.ListenAndServe())
}

func chirpValidatorHandler(w http.ResponseWriter, req *http.Request) {
	type BodyMessage struct {
		Body string `json:"body,omitempty"`
	}

	bodyMessage := BodyMessage{}
	res := ValidationResponse{
		Valid: true,
	}

	status := http.StatusOK
	deocdedMsg := json.NewDecoder(req.Body)

	err := deocdedMsg.Decode(&bodyMessage)
	if err != nil {
		res.Valid = false
		res.Error = "Something went wrong"
		status = http.StatusBadRequest
	}

	strArray := strings.Split(bodyMessage.Body, " ")
	for i, w := range strArray {
		if _, exists := ProfaneWords[w]; exists {
			strArray[i] = "****"
		}
	}

	res.CleanedBody = strings.Join(strArray, " ")
	if res.CleanedBody == "" {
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
		status = http.StatusInternalServerError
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
	cfg.FileServerHits.Swap(0)
	w.WriteHeader(http.StatusOK)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.FileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
