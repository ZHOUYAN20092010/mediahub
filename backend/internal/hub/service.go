// Package hub is the central orchestration layer: local nodes, agent ingest,
// scanning, metadata, third-party link expansion and stats.
package hub

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"mediahub/internal/config"
	"mediahub/internal/domain"
	"mediahub/internal/events"
	"mediahub/internal/integration"
	"mediahub/internal/metadata"
	"mediahub/internal/scanner"
	"mediahub/internal/store"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

func badRequest(msg string) error { return &Error{Status: http.StatusBadRequest, Message: msg} }
func notFound(msg string) error   { return &Error{Status: http.StatusNotFound, Message: msg} }
func conflict(msg string) error   { return &Error{Status: http.StatusConflict, Message: msg} }

const LocalNodeID = "hub-local"

type Service struct {
	cfg       config.Config
	store     domain.Store
	walker    *scanner.Walker
	bus       *events.Bus
	providers *metadata.Registry

	mu    sync.Mutex
	scans map[int64]*domain.ScanStatus
}

type Options struct {
	Config    config.Config
	Store     domain.Store
	Bus       *events.Bus
	Providers *metadata.Registry
}

func New(opts Options) (*Service, error) {
	bus := opts.Bus
	if bus == nil {
		bus = events.NewBus()
	}
	providers := opts.Providers
	if providers == nil {
		providers = metadata.NewRegistry()
	}
	s := &Service{
		cfg:       opts.Config,
		store:     opts.Store,
		walker:    &scanner.Walker{BatchSize: 300},
		bus:       bus,
		providers: providers,
		scans:     map[int64]*domain.ScanStatus{},
	}
	if err := s.ensureLocalNode(context.Background()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Service) ensureLocalNode(ctx context.Context) error {
	existing, err := s.store.GetNode(ctx, LocalNodeID)
	if err != nil {
		return err
	}
	created := time.Now().Format(time.RFC3339)
	if existing != nil && existing.CreatedAt != "" {
		created = existing.CreatedAt
	}
	name := s.cfg.NodeName
	if name == "" {
		name = "本机"
	}
	return s.store.UpsertNode(ctx, &domain.Node{
		ID:           LocalNodeID,
		Name:         name,
		Kind:         "hub",
		Address:      fmt.Sprintf("http://127.0.0.1:%d", s.cfg.Port),
		Version:      config.Version,
		Capabilities: []string{"scan", "agent-ingest", "integrations"},
		LastSeen:     time.Now().Format(time.RFC3339),
		CreatedAt:    created,
	})
}

func (s *Service) Store() domain.Store           { return s.store }
func (s *Service) Bus() *events.Bus              { return s.bus }
func (s *Service) Providers() *metadata.Registry { return s.providers }

func isOnline(n domain.Node) bool {
	if n.Kind == "hub" {
		return true
	}
	t, err := time.Parse(time.RFC3339, n.LastSeen)
	if err != nil {
		return false
	}
	return time.Since(t) < 90*time.Second
}

func NewID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "-" + hex.EncodeToString(b[:])
}

func newToken() string { return NewID("scan") }

// ---------------- system / nodes ----------------

func (s *Service) SystemInfo() map[string]any {
	providerNames := []string{}
	for _, p := range s.providers.List() {
		providerNames = append(providerNames, p.Name())
	}
	return map[string]any{
		"name":               "家庭资源中心",
		"version":            config.Version,
		"mode":               "hub",
		"node_id":            LocalNodeID,
		"api_version":        "v1",
		"metadata_providers": providerNames,
		"integration_kinds":  integration.SupportedKinds(),
		"playback":           "third-party",
	}
}

func (s *Service) ListNodes(ctx context.Context) ([]domain.Node, error) {
	nodes, err := s.store.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	for i := range nodes {
		if isOnline(nodes[i]) {
			nodes[i].Status = "online"
		} else {
			nodes[i].Status = "offline"
		}
	}
	return nodes, nil
}

func (s *Service) DeleteNode(ctx context.Context, id string) error {
	if id == LocalNodeID {
		return badRequest("本机节点不能删除")
	}
	n, err := s.store.GetNode(ctx, id)
	if err != nil {
		return err
	}
	if n == nil {
		return notFound("节点不存在")
	}
	return s.store.DeleteNode(ctx, id)
}

func (s *Service) RegisterAgent(ctx context.Context, req domain.AgentRegisterRequest) (*domain.Node, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, badRequest("节点名称不能为空")
	}
	now := time.Now().Format(time.RFC3339)
	id := strings.TrimSpace(req.NodeID)
	existing, _ := s.store.GetNode(ctx, id)
	if id == "" || (existing != nil && existing.Kind == "hub") {
		id = NewID("agent")
		existing = nil
	}
	created := now
	if existing != nil && existing.CreatedAt != "" {
		created = existing.CreatedAt
	}
	caps := req.Capabilities
	if caps == nil {
		caps = []string{"scan", "heartbeat"}
	}
	node := &domain.Node{
		ID:           id,
		Name:         req.Name,
		Kind:         "agent",
		Address:      strings.TrimSpace(req.Address),
		Version:      strings.TrimSpace(req.Version),
		Capabilities: caps,
		LastSeen:     now,
		CreatedAt:    created,
	}
	if err := s.store.UpsertNode(ctx, node); err != nil {
		return nil, err
	}
	node.Status = "online"
	s.bus.Publish(events.TopicNodeOnline, map[string]any{"node_id": node.ID, "name": node.Name})
	return node, nil
}

func (s *Service) Heartbeat(ctx context.Context, req domain.AgentHeartbeatRequest) error {
	if strings.TrimSpace(req.NodeID) == "" {
		return badRequest("node_id 不能为空")
	}
	n, err := s.store.GetNode(ctx, req.NodeID)
	if err != nil {
		return err
	}
	if n == nil {
		return notFound("节点不存在，请先注册")
	}
	if n.Kind == "hub" {
		return badRequest("hub 节点无需心跳")
	}
	return s.store.TouchNode(ctx, req.NodeID, time.Now().Format(time.RFC3339), strings.TrimSpace(req.Address))
}

// ---------------- sources / scanning ----------------

type CreateSourceRequest struct {
	NodeID   string `json:"node_id"`
	Name     string `json:"name"`
	RootPath string `json:"root_path"`
	ReadOnly bool   `json:"read_only"`
}

func (s *Service) CreateLocalSource(ctx context.Context, req CreateSourceRequest) (*domain.Source, error) {
	root := strings.TrimSpace(req.RootPath)
	if root == "" {
		return nil, badRequest("目录路径不能为空")
	}
	root = filepath.Clean(root)
	info, err := os.Stat(root)
	if err != nil {
		return nil, badRequest("目录不存在或无法访问：" + root)
	}
	if !info.IsDir() {
		return nil, badRequest("路径不是目录：" + root)
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = filepath.Base(root)
	}
	if existing, _ := s.store.FindSourceByRoot(ctx, LocalNodeID, filepath.ToSlash(root)); existing != nil {
		return nil, conflict("这个目录已经添加过了")
	}
	src := &domain.Source{
		NodeID:    LocalNodeID,
		Name:      name,
		RootPath:  filepath.ToSlash(root),
		ReadOnly:  req.ReadOnly,
		Enabled:   true,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	if err := s.store.CreateSource(ctx, src); err != nil {
		return nil, err
	}
	src.NodeName = s.cfg.NodeName
	if _, err := s.StartScan(ctx, src.ID); err != nil {
		return src, nil // source exists even if the scan could not start
	}
	return s.GetSource(ctx, src.ID)
}

func (s *Service) GetSource(ctx context.Context, id int64) (*domain.Source, error) {
	src, err := s.store.GetSource(ctx, id)
	if err != nil {
		return nil, err
	}
	if src == nil {
		return nil, notFound("来源不存在")
	}
	s.decorateSource(src)
	return src, nil
}

func (s *Service) decorateSource(src *domain.Source) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.scans[src.ID]; ok {
		src.ScanRunning = st.Running
		src.ScanError = st.Error
	}
}

func (s *Service) ListSources(ctx context.Context, nodeID string) ([]domain.Source, error) {
	items, err := s.store.ListSources(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		s.decorateSource(&items[i])
	}
	return items, nil
}

func (s *Service) DeleteSource(ctx context.Context, id int64) error {
	s.mu.Lock()
	st := s.scans[id]
	if st != nil && st.Running {
		s.mu.Unlock()
		return conflict("正在扫描中，暂时不能删除")
	}
	s.mu.Unlock()
	src, err := s.store.GetSource(ctx, id)
	if err != nil {
		return err
	}
	if src == nil {
		return notFound("来源不存在")
	}
	return s.store.DeleteSource(ctx, id)
}

type ScanTriggerResult struct {
	SourceID  int64  `json:"source_id"`
	Running   bool   `json:"running"`
	Message   string `json:"message"`
	StartedAt string `json:"started_at,omitempty"`
}

func (s *Service) StartScan(ctx context.Context, sourceID int64) (*ScanTriggerResult, error) {
	src, err := s.store.GetSource(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	if src == nil {
		return nil, notFound("来源不存在")
	}
	if src.NodeID != LocalNodeID {
		return nil, badRequest("该来源属于代理节点，请由代理节点扫描并上报")
	}
	s.mu.Lock()
	if st := s.scans[sourceID]; st != nil && st.Running {
		s.mu.Unlock()
		return nil, conflict("这个来源正在扫描中")
	}
	now := time.Now().Format(time.RFC3339)
	s.scans[sourceID] = &domain.ScanStatus{SourceID: sourceID, Running: true, StartedAt: now}
	s.mu.Unlock()

	go s.runLocalScan(src)
	return &ScanTriggerResult{SourceID: sourceID, Running: true, Message: "扫描已开始", StartedAt: now}, nil
}

func (s *Service) runLocalScan(src *domain.Source) {
	ctx := context.Background()
	token := newToken()
	s.bus.Publish(events.TopicScanStarted, map[string]any{"source_id": src.ID, "root_path": src.RootPath})

	scanned := 0
	added, updated, removed := 0, 0, 0
	progress := 0
	var scanErr error

	scanned, scanErr = s.walker.Walk(ctx, src.RootPath, func(batch []domain.Asset) error {
		a, u, err := s.store.UpsertAssets(ctx, src.NodeID, src.ID, token, batch)
		if err != nil {
			return err
		}
		added += a
		updated += u
		progress += len(batch)
		s.updateScanProgress(src.ID, progress, added, updated)
		return nil
	})
	if scanErr == nil {
		removed, scanErr = s.store.FinishScan(ctx, src.NodeID, token, src.ID)
	}

	s.mu.Lock()
	st := s.scans[src.ID]
	if st == nil {
		st = &domain.ScanStatus{SourceID: src.ID}
		s.scans[src.ID] = st
	}
	st.Running = false
	st.Scanned = scanned
	st.Added = added
	st.Updated = updated
	st.Removed = removed
	if scanErr != nil {
		st.Error = scanErr.Error()
	} else {
		st.Error = ""
	}
	s.mu.Unlock()

	payload := map[string]any{"source_id": src.ID, "scanned": scanned, "added": added, "updated": updated, "removed": removed}
	if scanErr != nil {
		payload["error"] = scanErr.Error()
	}
	s.bus.Publish(events.TopicScanFinished, payload)
}

func (s *Service) updateScanProgress(sourceID int64, scanned, added, updated int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.scans[sourceID]; ok {
		st.Scanned = scanned
		st.Added = added
		st.Updated = updated
	}
}

func (s *Service) ScanStatus(sourceID int64) domain.ScanStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.scans[sourceID]; ok {
		return *st
	}
	return domain.ScanStatus{SourceID: sourceID}
}

// ---------------- agent sync ----------------

func (s *Service) AgentSync(ctx context.Context, req domain.AgentSyncRequest) (*domain.AgentSyncResponse, error) {
	if strings.TrimSpace(req.NodeID) == "" {
		return nil, badRequest("node_id 不能为空")
	}
	if strings.TrimSpace(req.ScanToken) == "" {
		return nil, badRequest("scan_token 不能为空")
	}
	root := filepath.ToSlash(filepath.Clean(strings.TrimSpace(req.Source.RootPath)))
	if strings.TrimSpace(req.Source.RootPath) == "" {
		return nil, badRequest("source.root_path 不能为空")
	}
	node, err := s.store.GetNode(ctx, req.NodeID)
	if err != nil {
		return nil, err
	}
	if node == nil {
		return nil, notFound("节点不存在，请先注册")
	}
	if node.Kind == "hub" {
		return nil, badRequest("hub 节点不能作为代理同步")
	}
	_ = s.store.TouchNode(ctx, req.NodeID, time.Now().Format(time.RFC3339), "")

	src, err := s.store.FindSourceByRoot(ctx, req.NodeID, root)
	if err != nil {
		return nil, err
	}
	if src == nil {
		name := strings.TrimSpace(req.Source.Name)
		if name == "" {
			name = filepath.Base(root)
		}
		src = &domain.Source{
			NodeID:    req.NodeID,
			Name:      name,
			RootPath:  root,
			ReadOnly:  req.Source.ReadOnly,
			Enabled:   true,
			CreatedAt: time.Now().Format(time.RFC3339),
		}
		if err := s.store.CreateSource(ctx, src); err != nil {
			return nil, err
		}
	}

	resp := &domain.AgentSyncResponse{SourceID: src.ID}
	now := time.Now().Format(time.RFC3339)
	for i := range req.Assets {
		a := &req.Assets[i]
		if a.Path == "" {
			continue
		}
		if a.Name == "" {
			a.Name = filepath.Base(a.Path)
		}
		if a.RelPath == "" {
			a.RelPath = a.Name
		}
		if a.Kind == "" {
			a.Kind = scanner.Classify(a.Ext)
		}
		if a.Title == "" {
			a.Title = strings.TrimSuffix(a.Name, filepath.Ext(a.Name))
		}
		if a.Tags == nil {
			a.Tags = []string{}
		}
		if a.Meta == nil {
			a.Meta = map[string]any{}
		}
		if a.Mtime == "" {
			a.Mtime = now
		}
	}
	if len(req.Assets) > 0 {
		added, updated, err := s.store.UpsertAssets(ctx, req.NodeID, src.ID, req.ScanToken, req.Assets)
		if err != nil {
			return nil, err
		}
		resp.Added = added
		resp.Updated = updated
	}
	if req.Complete && req.Error == "" {
		removed, err := s.store.FinishScan(ctx, req.NodeID, req.ScanToken, src.ID)
		if err != nil {
			return nil, err
		}
		resp.Removed = removed
		payload := map[string]any{"source_id": src.ID, "node_id": req.NodeID, "scanned": resp.Added + resp.Updated, "added": resp.Added, "updated": resp.Updated, "removed": removed}
		if req.Error != "" {
			payload["error"] = req.Error
		}
		s.bus.Publish(events.TopicScanFinished, payload)
	}
	return resp, nil
}

// ---------------- assets ----------------

func (s *Service) ListAssets(ctx context.Context, f domain.AssetFilter) ([]domain.Asset, int, error) {
	items, total, err := s.store.ListAssets(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	integrations, err := s.store.ListIntegrations(ctx)
	if err == nil {
		for i := range items {
			items[i].Links = buildLinks(&items[i], integrations)
		}
	}
	return items, total, nil
}

func (s *Service) GetAsset(ctx context.Context, id int64) (*domain.Asset, error) {
	a, err := s.store.GetAsset(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, notFound("资源不存在")
	}
	integrations, _ := s.store.ListIntegrations(ctx)
	a.Links = buildLinks(a, integrations)
	return a, nil
}

func (s *Service) UpdateAsset(ctx context.Context, id int64, p domain.AssetPatch) (*domain.Asset, error) {
	if p.Title != nil {
		v := strings.TrimSpace(*p.Title)
		if len([]rune(v)) > 200 {
			return nil, badRequest("标题不能超过 200 个字")
		}
		p.Title = &v
	}
	if p.Creator != nil {
		v := strings.TrimSpace(*p.Creator)
		if len([]rune(v)) > 120 {
			return nil, badRequest("作者 / 创作者不能超过 120 个字")
		}
		p.Creator = &v
	}
	if p.Series != nil {
		v := strings.TrimSpace(*p.Series)
		if len([]rune(v)) > 120 {
			return nil, badRequest("系列不能超过 120 个字")
		}
		p.Series = &v
	}
	if p.Year != nil && (*p.Year < 0 || *p.Year > 3000) {
		return nil, badRequest("年份不合法")
	}
	if p.Rating != nil && (*p.Rating < 0 || *p.Rating > 5) {
		return nil, badRequest("评分应在 0 到 5 之间")
	}
	if p.Tags != nil {
		seen := map[string]bool{}
		clean := []string{}
		for _, t := range *p.Tags {
			t = strings.TrimSpace(t)
			if t == "" || seen[t] {
				continue
			}
			if len([]rune(t)) > 30 {
				return nil, badRequest("单个标签不能超过 30 个字")
			}
			seen[t] = true
			clean = append(clean, t)
			if len(clean) >= 30 {
				break
			}
		}
		p.Tags = &clean
	}
	a, err := s.store.UpdateAsset(ctx, id, p)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, notFound("资源不存在")
	}
	integrations, _ := s.store.ListIntegrations(ctx)
	a.Links = buildLinks(a, integrations)
	s.bus.Publish(events.TopicAssetUpdated, map[string]any{"asset_id": a.ID})
	return a, nil
}

func (s *Service) ListTags(ctx context.Context) ([]string, error) {
	return s.store.ListTags(ctx)
}

func (s *Service) Stats(ctx context.Context) (domain.Stats, error) {
	st, err := s.store.Stats(ctx)
	if err != nil {
		return st, err
	}
	nodes, err := s.ListNodes(ctx)
	if err == nil {
		st.NodeCount = len(nodes)
		st.OnlineNodes = 0
		for _, n := range nodes {
			if n.Status == "online" {
				st.OnlineNodes++
			}
		}
	}
	integrations, _ := s.store.ListIntegrations(ctx)
	for i := range st.Recent {
		st.Recent[i].Links = buildLinks(&st.Recent[i], integrations)
	}
	return st, nil
}

// ---------------- integrations (third-party links) ----------------

type CreateIntegrationRequest struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	URLTemplate string `json:"url_template"`
	Enabled     *bool  `json:"enabled"`
}

func (s *Service) ListIntegrations(ctx context.Context) ([]domain.Integration, error) {
	return s.store.ListIntegrations(ctx)
}

func (s *Service) CreateIntegration(ctx context.Context, req CreateIntegrationRequest) (*domain.Integration, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, badRequest("名称不能为空")
	}
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	if !integration.IsSupportedKind(kind) {
		return nil, badRequest("不支持的集成类型，可选：" + strings.Join(integration.SupportedKinds(), " / "))
	}
	tpl := strings.TrimSpace(req.URLTemplate)
	if tpl == "" {
		return nil, badRequest("链接模板不能为空")
	}
	if len(tpl) > 1000 {
		return nil, badRequest("链接模板过长")
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	it := &domain.Integration{
		Name:        name,
		Kind:        kind,
		URLTemplate: tpl,
		Enabled:     enabled,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	if err := s.store.CreateIntegration(ctx, it); err != nil {
		return nil, err
	}
	return it, nil
}

func (s *Service) DeleteIntegration(ctx context.Context, id int64) error {
	items, err := s.store.ListIntegrations(ctx)
	if err != nil {
		return err
	}
	found := false
	for _, it := range items {
		if it.ID == id {
			found = true
			break
		}
	}
	if !found {
		return notFound("集成不存在")
	}
	return s.store.DeleteIntegration(ctx, id)
}

func buildLinks(a *domain.Asset, integrations []domain.Integration) []domain.AssetLink {
	links := []domain.AssetLink{}
	for _, it := range integrations {
		if !it.Enabled {
			continue
		}
		u := integration.Expand(it.URLTemplate, a)
		if u == "" {
			continue
		}
		links = append(links, domain.AssetLink{IntegrationID: it.ID, Name: it.Name, Kind: it.Kind, URL: u})
	}
	return links
}

// OpenStore is a small convenience for tests and future alternate stores.
func OpenStore(path string) (domain.Store, error) {
	return store.Open(path)
}
