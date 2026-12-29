package domain

import "context"

// Asset kinds. Scanners classify files into these buckets.
const (
	KindVideo = "video"
	KindAudio = "audio"
	KindBook  = "book"
	KindImage = "image"
	KindDoc   = "doc"
	KindOther = "other"
)

// AllKinds is the canonical order used by stats and filters.
var AllKinds = []string{KindVideo, KindAudio, KindBook, KindImage, KindDoc, KindOther}

type Node struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Kind         string   `json:"kind"` // hub | agent
	Address      string   `json:"address"`
	Version      string   `json:"version"`
	Capabilities []string `json:"capabilities"`
	Status       string   `json:"status"` // online | offline
	LastSeen     string   `json:"last_seen"`
	CreatedAt    string   `json:"created_at"`
}

type Source struct {
	ID          int64  `json:"id"`
	NodeID      string `json:"node_id"`
	NodeName    string `json:"node_name,omitempty"`
	Name        string `json:"name"`
	RootPath    string `json:"root_path"`
	ReadOnly    bool   `json:"read_only"`
	Enabled     bool   `json:"enabled"`
	LastScanAt  string `json:"last_scan_at"`
	AssetCount  int    `json:"asset_count"`
	CreatedAt   string `json:"created_at"`
	ScanRunning bool   `json:"scan_running"`
	ScanError   string `json:"scan_error,omitempty"`
}

// AssetLink is a third-party open / play link built from a registered integration.
// The hub does not play media itself; it only expands templates.
type AssetLink struct {
	IntegrationID int64  `json:"integration_id"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	URL           string `json:"url"`
}

type Asset struct {
	ID         int64             `json:"id"`
	NodeID     string            `json:"node_id"`
	NodeName   string            `json:"node_name,omitempty"`
	SourceID   int64             `json:"source_id"`
	SourceName string            `json:"source_name,omitempty"`
	Path       string            `json:"path"`
	RelPath    string            `json:"rel_path"`
	Name       string            `json:"name"`
	Ext        string            `json:"ext"`
	Kind       string            `json:"kind"`
	Size       int64             `json:"size"`
	Mtime      string            `json:"mtime"`
	Title      string            `json:"title"`
	Creator    string            `json:"creator"`
	Year       int               `json:"year"`
	Series     string            `json:"series"`
	Tags       []string          `json:"tags"`
	Favorite   bool              `json:"favorite"`
	Rating     int               `json:"rating"`
	Meta       map[string]any    `json:"meta"`
	Links      []AssetLink       `json:"links,omitempty"`
	CreatedAt  string            `json:"created_at"`
	UpdatedAt  string            `json:"updated_at"`
	Extra      map[string]string `json:"extra,omitempty"`
}

type AssetFilter struct {
	Q        string
	Kind     string
	NodeID   string
	SourceID int64
	Tag      string
	Favorite *bool
	Sort     string
	Page     int
	PageSize int
}

type AssetPatch struct {
	Title    *string   `json:"title"`
	Creator  *string   `json:"creator"`
	Series   *string   `json:"series"`
	Year     *int      `json:"year"`
	Tags     *[]string `json:"tags"`
	Favorite *bool     `json:"favorite"`
	Rating   *int      `json:"rating"`
}

type Integration struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // jellyfin | emby | plex | player | url
	URLTemplate string `json:"url_template"`
	Enabled     bool   `json:"enabled"`
	CreatedAt   string `json:"created_at"`
}

type KindStat struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	Size  int64  `json:"size"`
}

type Stats struct {
	Total       int        `json:"total"`
	TotalSize   int64      `json:"total_size"`
	Favorites   int        `json:"favorites"`
	NodeCount   int        `json:"node_count"`
	OnlineNodes int        `json:"online_nodes"`
	SourceCount int        `json:"source_count"`
	ByKind      []KindStat `json:"by_kind"`
	Recent      []Asset    `json:"recent"`
}

type ScanStatus struct {
	SourceID  int64  `json:"source_id"`
	Running   bool   `json:"running"`
	StartedAt string `json:"started_at,omitempty"`
	Scanned   int    `json:"scanned"`
	Added     int    `json:"added"`
	Updated   int    `json:"updated"`
	Removed   int    `json:"removed"`
	Error     string `json:"error,omitempty"`
}

// ---- agent protocol payloads ----

type AgentRegisterRequest struct {
	NodeID       string   `json:"node_id,omitempty"`
	Name         string   `json:"name"`
	Address      string   `json:"address,omitempty"`
	Version      string   `json:"version,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

type AgentHeartbeatRequest struct {
	NodeID  string   `json:"node_id"`
	Address string   `json:"address,omitempty"`
	Roots   []string `json:"roots,omitempty"`
}

type AgentSyncRequest struct {
	NodeID    string `json:"node_id"`
	ScanToken string `json:"scan_token"`
	Source    struct {
		Name     string `json:"name"`
		RootPath string `json:"root_path"`
		ReadOnly bool   `json:"read_only"`
	} `json:"source"`
	Assets   []Asset `json:"assets"`
	Complete bool    `json:"complete"`
	Error    string  `json:"error,omitempty"`
}

type AgentSyncResponse struct {
	SourceID int64 `json:"source_id"`
	Added    int   `json:"added"`
	Updated  int   `json:"updated"`
	Removed  int   `json:"removed"`
}

// Store is the persistence port. Swapping SQLite for another store only
// requires another implementation of this interface.
type Store interface {
	Close() error

	UpsertNode(ctx context.Context, n *Node) error
	GetNode(ctx context.Context, id string) (*Node, error)
	ListNodes(ctx context.Context) ([]Node, error)
	DeleteNode(ctx context.Context, id string) error
	TouchNode(ctx context.Context, id, seenAt, address string) error

	CreateSource(ctx context.Context, s *Source) error
	GetSource(ctx context.Context, id int64) (*Source, error)
	FindSourceByRoot(ctx context.Context, nodeID, rootPath string) (*Source, error)
	ListSources(ctx context.Context, nodeID string) ([]Source, error)
	DeleteSource(ctx context.Context, id int64) error
	MarkSourceScanned(ctx context.Context, id int64, at string, count int) error

	ListAssets(ctx context.Context, f AssetFilter) ([]Asset, int, error)
	GetAsset(ctx context.Context, id int64) (*Asset, error)
	UpdateAsset(ctx context.Context, id int64, p AssetPatch) (*Asset, error)
	UpsertAssets(ctx context.Context, nodeID string, sourceID int64, scanToken string, items []Asset) (added, updated int, err error)
	FinishScan(ctx context.Context, nodeID, scanToken string, sourceID int64) (removed int, err error)
	Stats(ctx context.Context) (Stats, error)
	ListTags(ctx context.Context) ([]string, error)

	ListIntegrations(ctx context.Context) ([]Integration, error)
	CreateIntegration(ctx context.Context, it *Integration) error
	DeleteIntegration(ctx context.Context, id int64) error
}
