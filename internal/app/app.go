package app

import (
	"fmt"

	"github.com/atrevino89/gofarm/internal/handler"
	"net/http"
)

func Run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/users/", handler.Users)
	mux.HandleFunc("/users", handler.Users)
	fmt.Println("Server listening on :8080")
	return http.ListenAndServe(":8080", mux)
}
