// Package agent implements the lightweight scanner node. It only reads local
// directories and pushes index batches to the hub; it never serves media.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mediahub/internal/config"
	"mediahub/internal/domain"
	"mediahub/internal/scanner"
)

type Config struct {
	HubURL     string
	Token      string
	Name       string
	DataDir    string
	Roots      []string
	Interval   time.Duration
	HTTPClient *http.Client
}

type Agent struct {
	cfg    Config
	walker *scanner.Walker
	client *http.Client
	nodeID string
}

func New(cfg Config) *Agent {
	if cfg.Interval <= 0 {
		cfg.Interval = 30 * time.Minute
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	return &Agent{cfg: cfg, walker: &scanner.Walker{BatchSize: 300}, client: client}
}

func (a *Agent) NodeID() string { return a.nodeID }

func (a *Agent) idPath() string { return filepath.Join(a.cfg.DataDir, "agent_id") }

func (a *Agent) loadNodeID() string {
	if b, err := os.ReadFile(a.idPath()); err == nil {
		a.nodeID = strings.TrimSpace(string(b))
	}
	return a.nodeID
}

func (a *Agent) saveNodeID(id string) {
	a.nodeID = id
	_ = os.MkdirAll(a.cfg.DataDir, 0o755)
	_ = os.WriteFile(a.idPath(), []byte(id), 0o600)
}

func (a *Agent) post(ctx context.Context, path string, body any, out any) error {
	base := strings.TrimRight(a.cfg.HubURL, "/")
	if base == "" {
		return fmt.Errorf("hub url is empty")
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.cfg.Token != "" {
		req.Header.Set("X-Agent-Token", a.cfg.Token)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s: status %d: %s", path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("decode %s: %w", path, err)
		}
	}
	return nil
}

// Register registers this node with the hub (or re-registers with the saved id).
func (a *Agent) Register(ctx context.Context) error {
	a.loadNodeID()
	req := domain.AgentRegisterRequest{
		NodeID:       a.nodeID,
		Name:         a.cfg.Name,
		Version:      config.Version,
		Capabilities: []string{"scan", "heartbeat"},
	}
	var node domain.Node
	if err := a.post(ctx, "/api/v1/agent/register", req, &node); err != nil {
		return err
	}
	if node.ID != "" && node.ID != a.nodeID {
		a.saveNodeID(node.ID)
	}
	log.Printf("agent registered: id=%s name=%s", a.nodeID, a.cfg.Name)
	return nil
}

func (a *Agent) Heartbeat(ctx context.Context) error {
	if a.nodeID == "" {
		return fmt.Errorf("not registered")
	}
	req := domain.AgentHeartbeatRequest{NodeID: a.nodeID, Roots: a.cfg.Roots}
	return a.post(ctx, "/api/v1/agent/heartbeat", req, nil)
}

// ScanAll scans every configured root once and pushes batches to the hub.
func (a *Agent) ScanAll(ctx context.Context) error {
	if a.nodeID == "" {
		if err := a.Register(ctx); err != nil {
			return err
		}
	}
	var firstErr error
	for _, root := range a.cfg.Roots {
		if err := a.scanRoot(ctx, root); err != nil {
			log.Printf("scan %s failed: %v", root, err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (a *Agent) scanRoot(ctx context.Context, root string) error {
	abs, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		abs = root
	}
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("not a directory: %s", abs)
	}
	token := fmt.Sprintf("agent-%d", time.Now().UnixNano())
	rootSlash := filepath.ToSlash(abs)
	log.Printf("scanning %s", abs)

	base := domain.AgentSyncRequest{NodeID: a.nodeID, ScanToken: token}
	base.Source.Name = filepath.Base(abs)
	base.Source.RootPath = rootSlash
	base.Source.ReadOnly = true

	total := 0
	var walkErr error
	_, walkErr = a.walker.Walk(ctx, abs, func(batch []domain.Asset) error {
		req := base
		req.Assets = batch
		if err := a.post(ctx, "/api/v1/agent/sync", req, nil); err != nil {
			return err
		}
		total += len(batch)
		return nil
	})
	finalReq := base
	finalReq.Complete = true
	if walkErr != nil {
		finalReq.Error = walkErr.Error()
		log.Printf("scan %s aborted after %d files: %v", abs, total, walkErr)
	}
	if err := a.post(ctx, "/api/v1/agent/sync", finalReq, nil); err != nil {
		if walkErr == nil {
			return err
		}
	}
	if walkErr != nil {
		return walkErr
	}
	log.Printf("scan finished: %s (%d files)", abs, total)
	return nil
}

// RunOnce registers, scans all roots and sends a heartbeat. Useful for cron / tests.
func (a *Agent) RunOnce(ctx context.Context) error {
	if err := a.Register(ctx); err != nil {
		return err
	}
	err := a.ScanAll(ctx)
	_ = a.Heartbeat(ctx)
	return err
}

// Run keeps heartbeating and rescans on the configured interval until ctx ends.
func (a *Agent) Run(ctx context.Context) error {
	for {
		if err := a.Register(ctx); err == nil {
			break
		} else {
			log.Printf("register failed, retrying: %v", err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(10 * time.Second):
			}
		}
	}
	_ = a.ScanAll(ctx)
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()
	scanTicker := time.NewTicker(a.cfg.Interval)
	defer scanTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-heartbeat.C:
			if err := a.Heartbeat(ctx); err != nil {
				log.Printf("heartbeat failed: %v", err)
			}
		case <-scanTicker.C:
			if err := a.ScanAll(ctx); err != nil {
				log.Printf("periodic scan error: %v", err)
			}
		}
	}
}
