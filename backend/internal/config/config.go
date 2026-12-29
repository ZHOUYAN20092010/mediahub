package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const Version = "0.1.0"

type Config struct {
	Mode           string
	Port           int
	DBPath         string
	StaticDir      string
	DataDir        string
	NodeName       string
	HubURL         string
	AgentToken     string
	APIToken       string
	ScanRoots      []string
	FrameAncestors []string
	CORSOrigins    []string
}

// Load reads environment variables, then /data/options.json (Home Assistant
// add-on options) when present so the same binary works standalone and in HA.
func Load() Config {
	cfg := Config{
		Mode:           env("MODE", "hub"),
		Port:           envInt("PORT", 8105),
		DBPath:         env("DB_PATH", filepath.Join("data", "mediahub.db")),
		StaticDir:      env("STATIC_DIR", "static"),
		DataDir:        env("DATA_DIR", "data"),
		NodeName:       env("NODE_NAME", "本机"),
		HubURL:         env("HUB_URL", ""),
		AgentToken:     env("AGENT_TOKEN", ""),
		APIToken:       env("API_TOKEN", ""),
		FrameAncestors: split(env("FRAME_ANCESTORS", "*")),
		CORSOrigins:    split(env("CORS_ORIGINS", "http://127.0.0.1:5173,http://localhost:5173")),
	}
	if v := env("SCAN_ROOTS", ""); v != "" {
		cfg.ScanRoots = split(v)
	}

	// HA add-on writes options.json to /data/options.json.
	optionsPath := env("OPTIONS_PATH", "/data/options.json")
	if data, err := os.ReadFile(optionsPath); err == nil {
		var opts struct {
			NodeName   string `json:"node_name"`
			APIToken   string `json:"api_token"`
			AgentToken string `json:"agent_token"`
		}
		if json.Unmarshal(data, &opts) == nil {
			if opts.NodeName != "" {
				cfg.NodeName = opts.NodeName
			}
			if opts.APIToken != "" {
				cfg.APIToken = opts.APIToken
			}
			if opts.AgentToken != "" {
				cfg.AgentToken = opts.AgentToken
			}
		}
	}
	return cfg
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func split(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
