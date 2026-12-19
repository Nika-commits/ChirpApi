package main

import (
	"fmt"
	"log"
	"net/http"
)

const PORT int16 = 8080

func main() {
	mux := http.NewServeMux()
	s := http.Server{
		Handler: mux,
		Addr:    fmt.Sprintf(":%d", PORT),
	}

	mux.Handle("/", http.FileServer(http.Dir(".")))

	log.Printf("Serving files from %s on port: %d\n", http.Dir("."), PORT)
	log.Fatal(s.ListenAndServe())
}
