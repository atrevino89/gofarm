package app

import (
	"fmt"
	"net/http"

	"github.com/atrevino89/gofarm/internal/handler"
	"github.com/atrevino89/gofarm/internal/persistence"
)

func Run() error {
	repo := &persistence.MemoryRepository{}
	userHandler := handler.NewUserHandler(repo)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/users/", userHandler.Users)
	mux.HandleFunc("/users", userHandler.Users)
	fmt.Println("Server listening on :8080")
	return http.ListenAndServe(":8080", mux)
}
