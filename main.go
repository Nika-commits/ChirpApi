package main

import (
	"fmt"
	"net/http"
)

const PORT int16 = 8080

func main() {
	mux := http.NewServeMux()
	s := http.Server{
		Handler: mux,
		Addr:    fmt.Sprintf(":%d", PORT),
	}

	s.ListenAndServe()
}
