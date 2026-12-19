package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

const (
	PORT string = ":8080"
)

type apiConfig struct {
	FileServerHits atomic.Int32
}

type HandlerFunc func(http.ResponseWriter, *http.Request)

func main() {
	mux := http.NewServeMux()
	files := http.FileServer(http.Dir("."))
	apiCfg := apiConfig{}

	mux.Handle("/app", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(files)))
	mux.Handle("/assets/", files)
	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("GET /metrics", apiCfg.metricsHandler)
	mux.HandleFunc("POST /reset", apiCfg.reset)

	log.Printf("Serving files from %s on port: %s\n", http.Dir("."), PORT)

	s := http.Server{
		Addr:    PORT,
		Handler: mux,
	}
	log.Fatal(s.ListenAndServe())
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, req *http.Request) {
	count := cfg.FileServerHits.Load()

	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Hits: %d", count)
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
