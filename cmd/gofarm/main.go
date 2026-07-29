package main

import (
	"github.com/atrevino89/gofarm/internal/app"
	"log"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
