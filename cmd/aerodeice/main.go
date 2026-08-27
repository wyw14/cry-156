package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-156/internal/api"
	"github.com/wyw14/cry-156/internal/service"
)

func main() {
	defaults := service.DefaultConfig()
	address := flag.String("addr", "127.0.0.1:21256", "listen address")
	webRoot := flag.String("web", "web", "web asset directory")
	dataDir := flag.String("data", defaults.DataDir, "persistent data directory")
	fluidTable := flag.String("fluid-table", defaults.FluidTablePath, "fluid compatibility table")
	flag.Parse()

	config := defaults
	config.DataDir = *dataDir
	config.FluidTablePath = *fluidTable
	runtime, err := service.NewRuntime(config)
	if err != nil {
		log.Fatalf("initialize AeroDeice: %v", err)
	}
	handler := api.NewServer(runtime, *webRoot).Router()
	server := &http.Server{
		Addr:              *address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-shutdownSignals
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("shutdown AeroDeice: %v", err)
		}
	}()
	log.Printf("AeroDeice listening on %s", *address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serve AeroDeIce: %v", err)
	}
}
