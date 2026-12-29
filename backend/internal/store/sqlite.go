package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"mediahub/internal/domain"
)

type SQLite struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'agent',
  address TEXT NOT NULL DEFAULT '',
  version TEXT NOT NULL DEFAULT '',
  capabilities TEXT NOT NULL DEFAULT '[]',
  last_seen TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS sources (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  node_id TEXT NOT NULL,
  name TEXT NOT NULL,
  root_path TEXT NOT NULL,
  read_only INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1,
  last_scan_at TEXT NOT NULL DEFAULT '',
  asset_count INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL DEFAULT '',
  UNIQUE(node_id, root_path)
);
CREATE TABLE IF NOT EXISTS assets (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  node_id TEXT NOT NULL,
  source_id INTEGER NOT NULL,
  path TEXT NOT NULL,
  rel_path TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL,
  ext TEXT NOT NULL DEFAULT '',
  kind TEXT NOT NULL DEFAULT 'other',
  size INTEGER NOT NULL DEFAULT 0,
  mtime TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  creator TEXT NOT NULL DEFAULT '',
  year INTEGER NOT NULL DEFAULT 0,
  series TEXT NOT NULL DEFAULT '',
  tags TEXT NOT NULL DEFAULT '[]',
  favorite INTEGER NOT NULL DEFAULT 0,
  rating INTEGER NOT NULL DEFAULT 0,
  meta TEXT NOT NULL DEFAULT '{}',
  scan_token TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL DEFAULT '',
  UNIQUE(node_id, source_id, path)
);
CREATE INDEX IF NOT EXISTS idx_assets_source ON assets(source_id, scan_token);
CREATE INDEX IF NOT EXISTS idx_assets_kind ON assets(kind);
CREATE INDEX IF NOT EXISTS idx_assets_mtime ON assets(mtime);
CREATE TABLE IF NOT EXISTS integrations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  kind TEXT NOT NULL,
  url_template TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL DEFAULT ''
);
`

func Open(path string) (*SQLite, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.ToSlash(path) + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite works best with a single writer on small home deployments.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return &SQLite{db: db}, nil
}

func (s *SQLite) Close() error { return s.db.Close() }

func now() string { return time.Now().Format(time.RFC3339) }

func encodeStrings(v []string) string {
	if v == nil {
		return "[]"
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func decodeStrings(raw string) []string {
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func encodeMap(m map[string]any) string {
	if m == nil {
		return "{}"
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func decodeMap(raw string) map[string]any {
	out := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

// ---------------- nodes ----------------

func (s *SQLite) UpsertNode(ctx context.Context, n *domain.Node) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO nodes(id, name, kind, address, version, capabilities, last_seen, created_at)
VALUES(?,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET
  name=excluded.name, kind=excluded.kind, address=excluded.address,
  version=excluded.version, capabilities=excluded.capabilities, last_seen=excluded.last_seen`,
		n.ID, n.Name, n.Kind, n.Address, n.Version, encodeStrings(n.Capabilities), n.LastSeen, n.CreatedAt)
	return err
}

func (s *SQLite) scanNode(row interface{ Scan(...any) error }) (*domain.Node, error) {
	var n domain.Node
	var caps string
	err := row.Scan(&n.ID, &n.Name, &n.Kind, &n.Address, &n.Version, &caps, &n.LastSeen, &n.CreatedAt)
	if err != nil {
		return nil, err
	}
	n.Capabilities = decodeStrings(caps)
	return &n, nil
}

func (s *SQLite) GetNode(ctx context.Context, id string) (*domain.Node, error) {
	n, err := s.scanNode(s.db.QueryRowContext(ctx, `SELECT id,name,kind,address,version,capabilities,last_seen,created_at FROM nodes WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return n, err
}

func (s *SQLite) ListNodes(ctx context.Context) ([]domain.Node, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,kind,address,version,capabilities,last_seen,created_at FROM nodes ORDER BY CASE kind WHEN 'hub' THEN 0 ELSE 1 END, created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Node{}
	for rows.Next() {
		n, err := s.scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}

func (s *SQLite) DeleteNode(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM assets WHERE node_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sources WHERE node_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM nodes WHERE id=? AND kind != 'hub'`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLite) TouchNode(ctx context.Context, id, seenAt, address string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE nodes SET last_seen=?, address=CASE WHEN ?!='' THEN ? ELSE address END WHERE id=?`, seenAt, address, address, id)
	return err
}

// ---------------- sources ----------------

func (s *SQLite) CreateSource(ctx context.Context, src *domain.Source) error {
	res, err := s.db.ExecContext(ctx, `INSERT INTO sources(node_id,name,root_path,read_only,enabled,last_scan_at,asset_count,created_at) VALUES(?,?,?,?,?,?,?,?)`,
		src.NodeID, src.Name, src.RootPath, src.ReadOnly, src.Enabled, src.LastScanAt, src.AssetCount, src.CreatedAt)
	if err != nil {
		return err
	}
	src.ID, err = res.LastInsertId()
	return err
}

func (s *SQLite) scanSource(row interface{ Scan(...any) error }) (*domain.Source, error) {
	var src domain.Source
	err := row.Scan(&src.ID, &src.NodeID, &src.Name, &src.RootPath, &src.ReadOnly, &src.Enabled, &src.LastScanAt, &src.AssetCount, &src.CreatedAt, &src.NodeName)
	if err != nil {
		return nil, err
	}
	return &src, nil
}

const sourceSelect = `SELECT s.id,s.node_id,s.name,s.root_path,s.read_only,s.enabled,s.last_scan_at,s.asset_count,s.created_at,COALESCE(n.name,'') FROM sources s LEFT JOIN nodes n ON n.id=s.node_id `

func (s *SQLite) GetSource(ctx context.Context, id int64) (*domain.Source, error) {
	src, err := s.scanSource(s.db.QueryRowContext(ctx, sourceSelect+`WHERE s.id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return src, err
}

func (s *SQLite) FindSourceByRoot(ctx context.Context, nodeID, rootPath string) (*domain.Source, error) {
	src, err := s.scanSource(s.db.QueryRowContext(ctx, sourceSelect+`WHERE s.node_id=? AND s.root_path=?`, nodeID, rootPath))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return src, err
}

func (s *SQLite) ListSources(ctx context.Context, nodeID string) ([]domain.Source, error) {
	q := sourceSelect
	var args []any
	if nodeID != "" {
		q += `WHERE s.node_id=? `
		args = append(args, nodeID)
	}
	q += `ORDER BY s.id`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Source{}
	for rows.Next() {
		src, err := s.scanSource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *src)
	}
	return out, rows.Err()
}

func (s *SQLite) DeleteSource(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM assets WHERE source_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sources WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLite) MarkSourceScanned(ctx context.Context, id int64, at string, count int) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sources SET last_scan_at=?, asset_count=? WHERE id=?`, at, count, id)
	return err
}

// ---------------- assets ----------------

const assetCols = `a.id,a.node_id,COALESCE(n.name,''),a.source_id,COALESCE(s.name,''),a.path,a.rel_path,a.name,a.ext,a.kind,a.size,a.mtime,a.title,a.creator,a.year,a.series,a.tags,a.favorite,a.rating,a.meta,a.created_at,a.updated_at`

const assetFrom = ` FROM assets a LEFT JOIN sources s ON s.id=a.source_id LEFT JOIN nodes n ON n.id=a.node_id `

type scanner interface{ Scan(...any) error }

func scanAsset(row scanner) (*domain.Asset, error) {
	var a domain.Asset
	var tags, meta string
	var fav int
	err := row.Scan(&a.ID, &a.NodeID, &a.NodeName, &a.SourceID, &a.SourceName, &a.Path, &a.RelPath, &a.Name, &a.Ext, &a.Kind, &a.Size, &a.Mtime, &a.Title, &a.Creator, &a.Year, &a.Series, &tags, &fav, &a.Rating, &meta, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	a.Tags = decodeStrings(tags)
	a.Favorite = fav != 0
	a.Meta = decodeMap(meta)
	return &a, nil
}

func (s *SQLite) ListAssets(ctx context.Context, f domain.AssetFilter) ([]domain.Asset, int, error) {
	where := []string{"1=1"}
	args := []any{}
	if q := strings.TrimSpace(f.Q); q != "" {
		like := "%" + q + "%"
		where = append(where, `(a.title LIKE ? OR a.name LIKE ? OR a.path LIKE ? OR a.creator LIKE ? OR a.series LIKE ? OR a.tags LIKE ?)`)
		args = append(args, like, like, like, like, like, like)
	}
	if f.Kind != "" {
		where = append(where, `a.kind=?`)
		args = append(args, f.Kind)
	}
	if f.NodeID != "" {
		where = append(where, `a.node_id=?`)
		args = append(args, f.NodeID)
	}
	if f.SourceID > 0 {
		where = append(where, `a.source_id=?`)
		args = append(args, f.SourceID)
	}
	if f.Tag != "" {
		where = append(where, `a.tags LIKE ?`)
		args = append(args, `%"`+f.Tag+`"%`)
	}
	if f.Favorite != nil {
		where = append(where, `a.favorite=?`)
		if *f.Favorite {
			args = append(args, 1)
		} else {
			args = append(args, 0)
		}
	}
	cond := " WHERE " + strings.Join(where, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+assetFrom+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	order := ` ORDER BY a.id DESC`
	switch f.Sort {
	case "name":
		order = ` ORDER BY a.title COLLATE NOCASE ASC, a.id DESC`
	case "size":
		order = ` ORDER BY a.size DESC, a.id DESC`
	case "mtime":
		order = ` ORDER BY a.mtime DESC, a.id DESC`
	case "oldest":
		order = ` ORDER BY a.id ASC`
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 24
	}
	if f.PageSize > 200 {
		f.PageSize = 200
	}
	offset := (f.Page - 1) * f.PageSize
	rows, err := s.db.QueryContext(ctx, `SELECT `+assetCols+assetFrom+cond+order+` LIMIT ? OFFSET ?`, append(args, f.PageSize, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Asset{}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *a)
	}
	return out, total, rows.Err()
}

func (s *SQLite) GetAsset(ctx context.Context, id int64) (*domain.Asset, error) {
	a, err := scanAsset(s.db.QueryRowContext(ctx, `SELECT `+assetCols+assetFrom+`WHERE a.id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

func (s *SQLite) UpdateAsset(ctx context.Context, id int64, p domain.AssetPatch) (*domain.Asset, error) {
	a, err := s.GetAsset(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, nil
	}
	if p.Title != nil {
		a.Title = *p.Title
	}
	if p.Creator != nil {
		a.Creator = *p.Creator
	}
	if p.Series != nil {
		a.Series = *p.Series
	}
	if p.Year != nil {
		a.Year = *p.Year
	}
	if p.Tags != nil {
		a.Tags = *p.Tags
	}
	if p.Favorite != nil {
		a.Favorite = *p.Favorite
	}
	if p.Rating != nil {
		a.Rating = *p.Rating
	}
	a.UpdatedAt = now()
	fav := 0
	if a.Favorite {
		fav = 1
	}
	_, err = s.db.ExecContext(ctx, `UPDATE assets SET title=?,creator=?,year=?,series=?,tags=?,favorite=?,rating=?,updated_at=? WHERE id=?`,
		a.Title, a.Creator, a.Year, a.Series, encodeStrings(a.Tags), fav, a.Rating, a.UpdatedAt, id)
	if err != nil {
		return nil, err
	}
	return s.GetAsset(ctx, id)
}

func (s *SQLite) UpsertAssets(ctx context.Context, nodeID string, sourceID int64, scanToken string, items []domain.Asset) (int, int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()
	added, updated := 0, 0
	ts := now()
	stmtFind := tx.QueryRowContext
	for i := range items {
		it := &items[i]
		var existingID int64
		err := stmtFind(ctx, `SELECT id FROM assets WHERE node_id=? AND source_id=? AND path=?`, nodeID, sourceID, it.Path).Scan(&existingID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO assets(node_id,source_id,path,rel_path,name,ext,kind,size,mtime,title,creator,year,series,tags,favorite,rating,meta,scan_token,created_at,updated_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
				nodeID, sourceID, it.Path, it.RelPath, it.Name, it.Ext, it.Kind, it.Size, it.Mtime, it.Title, it.Creator, it.Year, it.Series, encodeStrings(it.Tags), 0, 0, encodeMap(it.Meta), scanToken, ts, ts)
			if err != nil {
				return 0, 0, err
			}
			added++
		} else if err != nil {
			return 0, 0, err
		} else {
			// Preserve user-managed metadata (title/tags/favorite/...) across rescans.
			_, err = tx.ExecContext(ctx, `UPDATE assets SET rel_path=?,name=?,ext=?,kind=?,size=?,mtime=?,scan_token=?,updated_at=?,
				title=CASE WHEN title='' THEN ? ELSE title END WHERE id=?`,
				it.RelPath, it.Name, it.Ext, it.Kind, it.Size, it.Mtime, scanToken, ts, it.Title, existingID)
			if err != nil {
				return 0, 0, err
			}
			updated++
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return added, updated, nil
}

func (s *SQLite) FinishScan(ctx context.Context, nodeID, scanToken string, sourceID int64) (int, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM assets WHERE source_id=? AND scan_token!=?`, sourceID, scanToken)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	var count int
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM assets WHERE source_id=?`, sourceID).Scan(&count)
	_ = s.MarkSourceScanned(ctx, sourceID, now(), count)
	return int(n), nil
}

func (s *SQLite) Stats(ctx context.Context) (domain.Stats, error) {
	st := domain.Stats{ByKind: []domain.KindStat{}, Recent: []domain.Asset{}}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(size),0), COALESCE(SUM(CASE WHEN favorite=1 THEN 1 ELSE 0 END),0) FROM assets`).Scan(&st.Total, &st.TotalSize, &st.Favorites); err != nil {
		return st, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT kind, COUNT(*), COALESCE(SUM(size),0) FROM assets GROUP BY kind`)
	if err != nil {
		return st, err
	}
	byKind := map[string]domain.KindStat{}
	for rows.Next() {
		var k domain.KindStat
		if err := rows.Scan(&k.Kind, &k.Count, &k.Size); err != nil {
			rows.Close()
			return st, err
		}
		byKind[k.Kind] = k
	}
	rows.Close()
	for _, kind := range domain.AllKinds {
		if k, ok := byKind[kind]; ok {
			st.ByKind = append(st.ByKind, k)
		}
	}
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes`).Scan(&st.NodeCount)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sources`).Scan(&st.SourceCount)
	recent, _, err := s.ListAssets(ctx, domain.AssetFilter{Page: 1, PageSize: 8, Sort: "recent"})
	if err != nil {
		return st, err
	}
	st.Recent = recent
	return st, nil
}

func (s *SQLite) ListTags(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tags FROM assets WHERE tags != '[]' AND tags != ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	out := []string{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		for _, tag := range decodeStrings(raw) {
			if tag != "" && !seen[tag] {
				seen[tag] = true
				out = append(out, tag)
			}
		}
	}
	return out, rows.Err()
}

// ---------------- integrations ----------------

func (s *SQLite) ListIntegrations(ctx context.Context) ([]domain.Integration, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,kind,url_template,enabled,created_at FROM integrations ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Integration{}
	for rows.Next() {
		var it domain.Integration
		var enabled int
		if err := rows.Scan(&it.ID, &it.Name, &it.Kind, &it.URLTemplate, &enabled, &it.CreatedAt); err != nil {
			return nil, err
		}
		it.Enabled = enabled != 0
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *SQLite) CreateIntegration(ctx context.Context, it *domain.Integration) error {
	res, err := s.db.ExecContext(ctx, `INSERT INTO integrations(name,kind,url_template,enabled,created_at) VALUES(?,?,?,?,?)`,
		it.Name, it.Kind, it.URLTemplate, it.Enabled, it.CreatedAt)
	if err != nil {
		return err
	}
	it.ID, err = res.LastInsertId()
	return err
}

func (s *SQLite) DeleteIntegration(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM integrations WHERE id=?`, id)
	return err
}
