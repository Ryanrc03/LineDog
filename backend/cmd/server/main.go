package main

import (
	"log"
	"net/http"
	"os"

	"linedog/backend/internal/api"
	"linedog/backend/internal/realtime"
	"linedog/backend/internal/store"
)

func main() {
	port := os.Getenv("BACKEND_PORT")
	if port == "" {
		port = "8080"
	}

	s := store.New()
	h := realtime.NewHub()
	srv := api.NewServer(s, h)

	addr := "0.0.0.0:" + port
	log.Printf("LineDog backend listening on %s", addr)
	if err := http.ListenAndServe(addr, srv.Routes()); err != nil {
		log.Fatal(err)
	}
}
