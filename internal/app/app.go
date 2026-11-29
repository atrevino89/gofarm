package app

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/atrevino89/gofarm/internal/handler"
	"github.com/atrevino89/gofarm/internal/persistence"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func Run() error {
	db, err := sql.Open("pgx", "postgres://gofarm:gofarm@localhost:5432/gofarm?sslmode=disable")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		return fmt.Errorf("sql open err %w", err)
	}

	repo := persistence.NewPostgresRepository(db)
	userHandler := handler.NewUserHandler(repo)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/users/", userHandler.Users)
	mux.HandleFunc("/users", userHandler.Users)
	fmt.Println("Server listening on :8080")
	return http.ListenAndServe(":8080", mux)
}
