package main

import (
	"context"
	"log"

	"github.com/RakhimovAns/task/internal/app"
)

func main() {
	if err := app.New().Run(context.Background()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
