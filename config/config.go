package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds the runtime knobs for an engine instance. Dir is the directory
// that will hold diff.sqlite, the chunk/ tree and journal.wal. Addr is the HTTP
// listen address. ChunkSize is the fixed block size in bytes. Port is the
// host-facing port recorded for the ops page.
type Config struct {
	Dir       string
	Addr      string
	ChunkSize int
	Quota     int
	Port      int
}

// FromEnv overlays environment variables on top of a base config. Values that
// are absent in the environment are left untouched so callers can pass a
// pre-populated default.
func FromEnv(base Config) Config {
	if v := os.Getenv(envPrefix() + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(envPrefix() + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(envPrefix() + "_CHUNK"); v != "" {
		base.ChunkSize = atoi(v)
	}
	if v := os.Getenv(envPrefix() + "_QUOTA"); v != "" {
		base.Quota = atoi(v)
	}
	if v := os.Getenv(envPrefix() + "_PORT"); v != "" {
		base.Port = atoi(v)
	}
	return base
}

// Normalize validates and fills defaults. Dir defaults to "data", Addr to
// ":8080", ChunkSize to 2048, Quota to 4096. An address without a colon is
// rejected because the HTTP server would silently bind to a random port.
func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if !strings.Contains(c.Addr, ":") {
		return c, fmt.Errorf("addr must include port")
	}
	if c.ChunkSize <= 0 {
		c.ChunkSize = 2048
	}
	if c.ChunkSize < 64 {
		c.ChunkSize = 64
	}
	if c.Quota <= 0 {
		c.Quota = 4096
	}
	if c.Port <= 0 {
		c.Port = 18107
	}
	return c, nil
}

func envPrefix() string {
	return strings.ToUpper(strings.ReplaceAll("blobdiff", "-", "_"))
}

func atoi(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return n
		}
		n = n*10 + int(c-'0')
	}
	return n
}
