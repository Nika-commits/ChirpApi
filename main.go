package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

const (
	PORT int16 = 8080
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
	mux.HandleFunc("/healthz", CheckHealth)
	mux.HandleFunc("/metrics", apiCfg.getfileServerHits)
	mux.HandleFunc("/reset", apiCfg.reset)

	log.Printf("Serving files from %s on port: %d\n", http.Dir("."), PORT)

	s := http.Server{
		Addr:    fmt.Sprintf(":%d", PORT),
		Handler: mux,
	}
	log.Fatal(s.ListenAndServe())
}

func (cfg *apiConfig) getfileServerHits(w http.ResponseWriter, req *http.Request) {
	count := cfg.FileServerHits.Load()

	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Hits: %d", count)
}

func CheckHealth(w http.ResponseWriter, req *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (cfg *apiConfig) reset(w http.ResponseWriter, req *http.Request) {
	cfg.FileServerHits.Swap(0)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte{})
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.FileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
