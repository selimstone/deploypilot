package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/selimstone/deploypilot/internal/controlplane"
)

func main() {
	runtime, err := controlplane.New()
	if err != nil {
		log.Fatalf("start Control Plane: %v", err)
	}
	defer runtime.Close()

	port := runtime.Port
	if port == "" {
		port = "3000"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           runtime.Handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("DeployPilot Control Plane listening on port %s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("Control Plane stopped: %v", err)
		os.Exit(1)
	}
}
