// Command mediahub is both the hub server and the lightweight scan agent.
//
//	hub:   mediahub                       (default, serves API + built frontend)
//	agent: mediahub -mode agent -hub http://hub:8105 -token xxx -name NAS -root /media
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"mediahub/internal/agent"
	"mediahub/internal/api"
	"mediahub/internal/config"
	"mediahub/internal/events"
	"mediahub/internal/hub"
	"mediahub/internal/metadata"
	"mediahub/internal/store"
)

type rootList []string

func (r *rootList) String() string { return strings.Join(*r, ",") }
func (r *rootList) Set(v string) error {
	if v = strings.TrimSpace(v); v != "" {
		*r = append(*r, v)
	}
	return nil
}

func main() {
	cfg := config.Load()

	var roots rootList
	roots = append(roots, cfg.ScanRoots...)
	var (
		showVersion = flag.Bool("version", false, "print version and exit")
		interval    = flag.Int("interval", 30, "agent rescan interval in minutes")
		once        = flag.Bool("once", false, "agent: scan once and exit")
	)
	flag.StringVar(&cfg.Mode, "mode", cfg.Mode, "hub | agent")
	flag.IntVar(&cfg.Port, "port", cfg.Port, "hub listen port")
	flag.StringVar(&cfg.DBPath, "db", cfg.DBPath, "sqlite database path (hub)")
	flag.StringVar(&cfg.StaticDir, "static", cfg.StaticDir, "built frontend directory (hub)")
	flag.StringVar(&cfg.DataDir, "data", cfg.DataDir, "data directory")
	flag.StringVar(&cfg.NodeName, "name", cfg.NodeName, "node display name")
	flag.StringVar(&cfg.HubURL, "hub", cfg.HubURL, "hub url (agent)")
	flag.StringVar(&cfg.AgentToken, "token", cfg.AgentToken, "agent token")
	flag.StringVar(&cfg.APIToken, "api-token", cfg.APIToken, "management API bearer token")
	flag.Var(&roots, "root", "directory root to scan (agent, repeatable)")
	flag.Parse()

	if *showVersion {
		fmt.Println("mediahub", config.Version)
		return
	}

	if cfg.Mode == "agent" {
		runAgent(cfg, roots, time.Duration(*interval)*time.Minute, *once)
		return
	}
	runHub(cfg)
}

func runHub(cfg config.Config) {
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	svc, err := hub.New(hub.Options{
		Config:    cfg,
		Store:     st,
		Bus:       events.NewBus(),
		Providers: metadata.NewRegistry(),
	})
	if err != nil {
		log.Fatalf("init hub: %v", err)
	}
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           api.NewServer(cfg, svc).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Printf("mediahub hub %s listening on http://0.0.0.0:%d (db=%s)", config.Version, cfg.Port, cfg.DBPath)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
	log.Println("hub stopped")
}

func runAgent(cfg config.Config, roots []string, interval time.Duration, once bool) {
	if cfg.HubURL == "" {
		log.Fatal("agent mode requires -hub <http://hub:8105>")
	}
	if cfg.NodeName == "" || cfg.NodeName == "本机" {
		if host, err := os.Hostname(); err == nil {
			cfg.NodeName = host
		}
	}
	a := agent.New(agent.Config{
		HubURL:   cfg.HubURL,
		Token:    cfg.AgentToken,
		Name:     cfg.NodeName,
		DataDir:  cfg.DataDir,
		Roots:    roots,
		Interval: interval,
	})
	if once {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := a.RunOnce(ctx); err != nil {
			log.Fatalf("agent run failed: %v", err)
		}
		log.Printf("agent one-shot finished, node_id=%s", a.NodeID())
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := a.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("agent stopped: %v", err)
	}
}
