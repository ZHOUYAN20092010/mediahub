// Package scanner walks a directory tree and turns regular files into Asset
// records. It streams in batches so huge libraries do not blow up memory.
package scanner

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"mediahub/internal/domain"
)

var skipDirs = map[string]bool{
	"@eaDir": true, "#recycle": true, "$RECYCLE.BIN": true,
	"System Volume Information": true, "node_modules": true,
	"lost+found": true, ".git": true, ".svn": true, "__pycache__": true,
}

var skipFiles = map[string]bool{
	"Thumbs.db": true, "thumbs.db": true, "desktop.ini": true, ".DS_Store": true,
}

var kindByExt = map[string]string{}

func init() {
	add := func(kind string, exts ...string) {
		for _, e := range exts {
			kindByExt[e] = kind
		}
	}
	add(domain.KindVideo, "mp4", "mkv", "avi", "mov", "wmv", "flv", "webm", "m4v", "ts", "m2ts", "rmvb", "rm", "mpg", "mpeg", "3gp", "vob", "ogv")
	add(domain.KindAudio, "mp3", "flac", "wav", "aac", "m4a", "ogg", "wma", "ape", "opus", "alac", "aiff", "dsf")
	add(domain.KindBook, "epub", "mobi", "azw3", "azw", "cbz", "cbr", "cb7", "pdf", "djvu", "txt", "md")
	add(domain.KindImage, "jpg", "jpeg", "png", "gif", "webp", "bmp", "heic", "heif", "tiff", "tif", "svg", "raw", "cr2", "cr3", "nef", "arw", "dng", "psd")
	add(domain.KindDoc, "doc", "docx", "xls", "xlsx", "ppt", "pptx", "csv", "rtf", "odt", "ods", "odp")
}

// Classify returns the asset kind for an extension (without dot).
func Classify(ext string) string {
	if k, ok := kindByExt[strings.ToLower(ext)]; ok {
		return k
	}
	return domain.KindOther
}

type Walker struct {
	BatchSize int
}

// Walk scans root and calls emit for every batch. It returns the number of
// files seen. Directories that are hidden or system-specific are skipped.
func (w *Walker) Walk(ctx context.Context, root string, emit func([]domain.Asset) error) (int, error) {
	root = filepath.Clean(root)
	info, err := filepath.Abs(root)
	if err == nil {
		root = info
	}
	bs := w.BatchSize
	if bs <= 0 {
		bs = 300
	}
	batch := make([]domain.Asset, 0, bs)
	total := 0
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := emit(batch); err != nil {
			return err
		}
		batch = batch[:0]
		return nil
	}

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Root itself is unreadable: fail loudly so the source is not wiped.
			if path == root {
				return err
			}
			// Unreadable subdirectory: skip it instead of aborting the scan.
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || skipDirs[name]) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || !d.Type().IsRegular() {
			return nil
		}
		if strings.HasPrefix(name, ".") || skipFiles[name] {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
		title := strings.TrimSuffix(name, filepath.Ext(name))
		batch = append(batch, domain.Asset{
			Path:    filepath.ToSlash(path),
			RelPath: filepath.ToSlash(rel),
			Name:    name,
			Ext:     ext,
			Kind:    Classify(ext),
			Size:    info.Size(),
			Mtime:   info.ModTime().Format(time.RFC3339),
			Title:   title,
			Tags:    []string{},
			Meta:    map[string]any{},
		})
		total++
		if len(batch) >= bs {
			return flush()
		}
		return nil
	})
	if err != nil {
		return total, err
	}
	if err := flush(); err != nil {
		return total, err
	}
	return total, nil
}
