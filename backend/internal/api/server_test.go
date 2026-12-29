package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mediahub/internal/agent"
	"mediahub/internal/api"
	"mediahub/internal/config"
	"mediahub/internal/events"
	"mediahub/internal/hub"
	"mediahub/internal/metadata"
	"mediahub/internal/store"
)

func request(t *testing.T, method, url string, body any, headers map[string]string) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestHubAndAgentFlow(t *testing.T) {
	tmp := t.TempDir()
	media := filepath.Join(tmp, "media")
	if err := os.MkdirAll(media, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"movie.mp4", "song.flac", "book.epub", "cover.jpg", "notes.pdf", ".hidden.mp4"} {
		p := filepath.Join(media, name)
		if err := os.WriteFile(p, []byte("sample-"+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sub := filepath.Join(media, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "pic.png"), []byte("img"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Port:           0,
		DBPath:         filepath.Join(tmp, "hub.db"),
		StaticDir:      filepath.Join(tmp, "static"),
		DataDir:        filepath.Join(tmp, "data"),
		NodeName:       "测试主机",
		AgentToken:     "agent-secret",
		FrameAncestors: []string{"*"},
	}
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc, err := hub.New(hub.Options{Config: cfg, Store: st, Bus: events.NewBus(), Providers: metadata.NewRegistry()})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(api.NewServer(cfg, svc).Handler())
	defer ts.Close()

	// system info + health
	code, raw := request(t, "GET", ts.URL+"/api/v1/system/info", nil, nil)
	if code != 200 {
		t.Fatalf("system info: %d %s", code, raw)
	}

	// create local source (auto scan)
	code, raw = request(t, "POST", ts.URL+"/api/v1/sources", map[string]any{"root_path": media, "read_only": true}, nil)
	if code != 201 {
		t.Fatalf("create source: %d %s", code, raw)
	}
	var src struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &src)

	deadline := time.Now().Add(5 * time.Second)
	for {
		_, raw = request(t, "GET", fmt.Sprintf("%s/api/v1/sources/%d/status", ts.URL, src.ID), nil, nil)
		var st domainScan
		_ = json.Unmarshal(raw, &st)
		if !st.Running {
			if st.Error != "" {
				t.Fatalf("scan error: %s", st.Error)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("local scan timeout")
		}
		time.Sleep(50 * time.Millisecond)
	}

	code, raw = request(t, "GET", ts.URL+"/api/v1/assets?page_size=50", nil, nil)
	if code != 200 {
		t.Fatalf("list assets: %d %s", code, raw)
	}
	var list struct {
		Items []struct {
			ID   int64  `json:"id"`
			Kind string `json:"kind"`
			Name string `json:"name"`
		} `json:"items"`
		Total int `json:"total"`
	}
	_ = json.Unmarshal(raw, &list)
	if list.Total != 6 {
		t.Fatalf("expected 6 assets, got %d: %s", list.Total, raw)
	}

	// patch metadata
	code, raw = request(t, "PATCH", fmt.Sprintf("%s/api/v1/assets/%d", ts.URL, list.Items[0].ID), map[string]any{
		"title": "改过的标题", "tags": []string{"收藏", "测试"}, "favorite": true, "rating": 4,
	}, nil)
	if code != 200 {
		t.Fatalf("patch asset: %d %s", code, raw)
	}

	// integration link expansion
	code, raw = request(t, "POST", ts.URL+"/api/v1/integrations", map[string]any{
		"name": "Jellyfin 搜索", "kind": "jellyfin", "url_template": "http://jf.local/web/#/search?query={title_enc}",
	}, nil)
	if code != 201 {
		t.Fatalf("create integration: %d %s", code, raw)
	}
	code, raw = request(t, "GET", fmt.Sprintf("%s/api/v1/assets/%d", ts.URL, list.Items[0].ID), nil, nil)
	if code != 200 || !bytes.Contains(raw, []byte("jellyfin")) || !bytes.Contains(raw, []byte("%E6%94%B9")) {
		t.Fatalf("asset links missing: %d %s", code, raw)
	}

	// agent requires token
	code, _ = request(t, "POST", ts.URL+"/api/v1/agent/register", map[string]any{"name": "NAS"}, nil)
	if code != 401 {
		t.Fatalf("agent without token should 401, got %d", code)
	}

	// agent run-once against a separate directory
	agentRoot := filepath.Join(tmp, "nas")
	if err := os.MkdirAll(agentRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ep01.mkv", "ep02.mkv"} {
		_ = os.WriteFile(filepath.Join(agentRoot, name), []byte("video"), 0o644)
	}
	a := agent.New(agent.Config{
		HubURL: ts.URL, Token: "agent-secret", Name: "NAS 节点",
		DataDir: filepath.Join(tmp, "agent-data"), Roots: []string{agentRoot},
	})
	if err := a.RunOnce(context.Background()); err != nil {
		t.Fatalf("agent run: %v", err)
	}

	code, raw = request(t, "GET", ts.URL+"/api/v1/assets?page_size=50", nil, nil)
	_ = json.Unmarshal(raw, &list)
	if list.Total != 8 {
		t.Fatalf("expected 8 assets after agent sync, got %d", list.Total)
	}
	code, raw = request(t, "GET", ts.URL+"/api/v1/nodes", nil, nil)
	if code != 200 || !bytes.Contains(raw, []byte("NAS 节点")) {
		t.Fatalf("agent node missing: %d %s", code, raw)
	}

	// stats
	code, raw = request(t, "GET", ts.URL+"/api/v1/stats", nil, nil)
	if code != 200 || !bytes.Contains(raw, []byte(`"video"`)) || !bytes.Contains(raw, []byte(`"online_nodes":2`)) {
		t.Fatalf("stats unexpected: %d %s", code, raw)
	}
}

type domainScan struct {
	Running bool   `json:"running"`
	Error   string `json:"error"`
}
