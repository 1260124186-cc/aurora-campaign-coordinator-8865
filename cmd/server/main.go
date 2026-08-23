package main

import (
	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/httpapi"
	"aurora-campaign-coordinator/internal/service"
	"log"
	"net/http"
	"os"
)

func main() {
	addr := os.Getenv("AURORA_ADDR")
	if addr == "" {
		addr = "127.0.0.1:18162"
	}
	repo := campaign.NewRepository()
	svc := service.New(repo)
	server := httpapi.New(svc)
	log.Printf("aurora campaign coordinator listening on %s", addr)
	if err := http.ListenAndServe(addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
