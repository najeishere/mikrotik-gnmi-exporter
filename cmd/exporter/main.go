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

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/viper"

	"github.com/mikrotik-gnmi-exporter/internal/client"
	"github.com/mikrotik-gnmi-exporter/internal/collector"
	"github.com/mikrotik-gnmi-exporter/internal/config"
	"github.com/mikrotik-gnmi-exporter/pkg/metrics"
)

func main() {
	cfg := config.Default()
	flag.StringVar(&cfg.Target, "target", cfg.Target, "MikroTik target (IP/FQDN)")
	flag.StringVar(&cfg.Username, "user", cfg.Username, "Username")
	flag.StringVar(&cfg.Password, "pass", cfg.Password, "Password")
	flag.IntVar(&cfg.Port, "port", cfg.Port, "gNMI port")
	flag.BoolVar(&cfg.Insecure, "insecure", cfg.Insecure, "Skip TLS verify")
	flag.DurationVar(&cfg.Interval, "interval", cfg.Interval, "Scrape interval")
	flag.StringVar(&cfg.ListenAddr, "listen", cfg.ListenAddr, "Listen address")
	flag.StringVar(&cfg.MetricsPath, "path", cfg.MetricsPath, "Metrics path")
	flag.Parse()

	viper.SetConfigFile("config.yaml")
	viper.SetConfigType("yaml")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err == nil {
		viper.Unmarshal(cfg)
	}

	if cfg.Target == "" || cfg.Username == "" {
		log.Fatal("target and username are required (via flags or config.yaml)")
	}

	reg := prometheus.NewRegistry()
	metrics.RegisterAll(reg)

	gnmiClient, err := client.New(cfg.Target, cfg.Port, cfg.Username, cfg.Password, cfg.Insecure)
	if err != nil {
		log.Fatalf("gNMI connect: %v", err)
	}
	defer gnmiClient.Close()

	coll := collector.New(gnmiClient, cfg.Interval)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		if err := coll.Run(ctx); err != nil && err != context.Canceled {
			log.Printf("Collector error: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.Handle(cfg.MetricsPath, promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:         cfg.ListenAddr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	go func() {
		log.Printf("Exporter listening on %s%s", cfg.ListenAddr, cfg.MetricsPath)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("Shutting down...")
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	srv.Shutdown(shutdownCtx)
}