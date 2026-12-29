// Package integration expands third-party playback / open links.
// Built-in support is template based (jellyfin, emby, plex, vlc/potplayer
// protocols, custom URL), so adding a new service usually needs no code.
package integration

import (
	"net/url"
	"strings"

	"mediahub/internal/domain"
)

var supportedKinds = []string{"jellyfin", "emby", "plex", "player", "url"}

func SupportedKinds() []string { return supportedKinds }

func IsSupportedKind(kind string) bool {
	for _, k := range supportedKinds {
		if k == kind {
			return true
		}
	}
	return false
}

// Expand fills a URL template with URL-encoded asset fields.
//
// Placeholders: {id} {path} {rel_path} {name} {title} {creator} {series} {ext} {kind}
// Both raw and URL-encoded forms are available: {path_enc} etc.
func Expand(tpl string, a *domain.Asset) string {
	if strings.TrimSpace(tpl) == "" || a == nil {
		return ""
	}
	raw := map[string]string{
		"id":       itoa(a.ID),
		"path":     a.Path,
		"rel_path": a.RelPath,
		"name":     a.Name,
		"title":    a.Title,
		"creator":  a.Creator,
		"series":   a.Series,
		"ext":      a.Ext,
		"kind":     a.Kind,
	}
	out := tpl
	for k, v := range raw {
		out = strings.ReplaceAll(out, "{"+k+"}", v)
		out = strings.ReplaceAll(out, "{"+k+"_enc}", url.QueryEscape(v))
		out = strings.ReplaceAll(out, "{"+k+"_path}", url.PathEscape(v))
	}
	return out
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
