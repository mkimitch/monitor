package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"monitor/pkg/config"
	"monitor/pkg/exporter"
	"monitor/pkg/scheduler"
	"monitor/pkg/server"
	"monitor/pkg/storage"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfgPath := env("CONFIG", "config.yaml")
	schemaPath := env("SCHEMA", "pkg/config/schema.json")
	storeKind := env("STORE", "sqlite") // sqlite | postgres
	dsn := env("DSN", "")               // sqlite DSN or postgres URL

	cfg, err := config.Load(cfgPath, schemaPath)
	if err != nil {
		log.Fatalf("config load/validate: %v", err)
	}
	log.Printf("loaded %d services", len(cfg.Services))

	st, err := storage.Open(ctx, storage.FactoryArgs{DSN: dsn, Store: storeKind})
	if err != nil {
		log.Fatalf("open storage: %v", err)
	}
	defer st.Close()

	// Launch minimal scheduler
	scheduler.Start(ctx, cfg, st)
	log.Printf("scheduler started (STORE=%s)", storeKind)

	// Start dashboard server
	dashboardAddr := env("DASHBOARD_ADDR", "localhost:8090")
	srv := server.New(st)
	go func() {
		if err := srv.Start(dashboardAddr); err != nil {
			log.Printf("dashboard server error: %v", err)
		}
	}()
	log.Printf("dashboard available at http://%s", dashboardAddr)
	
	// Start Prometheus metrics exporter
	metricsAddr := env("METRICS_ADDR", "localhost:9090")
	go func() {
		if err := exporter.StartMetricsServer(metricsAddr, st); err != nil {
			log.Printf("metrics server error: %v", err)
		}
	}()
	log.Printf("prometheus metrics available at http://%s/metrics", metricsAddr)

	// Block until Ctrl+C
	waitForSignal()
	log.Println("shutting down...")
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func waitForSignal() {
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)
	<-sigc
}
