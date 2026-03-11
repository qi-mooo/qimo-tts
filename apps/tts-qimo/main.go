package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	cfg := loadConfig()
	app := newServer(cfg)

	server := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      cfg.ReceiveTimeout + 30*time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("starting tts server on %s", cfg.ListenAddr)
	if cfg.Proxy != "" {
		log.Printf("proxy enabled via %s", cfg.Proxy)
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server exited: %v", err)
	}
}
