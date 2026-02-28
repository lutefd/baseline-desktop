package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Entry struct {
	FetchedAt time.Time       `json:"fetchedAt"`
	Payload   json.RawMessage `json:"payload"`
}

type Store struct {
	baseDir string
}

func NewStore() (*Store, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user config dir: %w", err)
	}
	base := filepath.Join(cfgDir, "baseline-desktop", "cache")
	if err := os.MkdirAll(base, 0o700); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}
	return &Store{baseDir: base}, nil
}

func (s *Store) Save(namespace, key string, payload interface{}) error {
	if namespace == "" || key == "" {
		return fmt.Errorf("namespace and key are required")
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	entry := Entry{FetchedAt: time.Now().UTC(), Payload: raw}
	buf, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal entry: %w", err)
	}

	nsDir := filepath.Join(s.baseDir, sanitize(namespace))
	if err := os.MkdirAll(nsDir, 0o700); err != nil {
		return fmt.Errorf("create namespace dir: %w", err)
	}
	return os.WriteFile(filepath.Join(nsDir, sanitize(key)+".json"), buf, 0o600)
}

func (s *Store) Load(namespace, key string, out interface{}) (time.Time, error) {
	path := filepath.Join(s.baseDir, sanitize(namespace), sanitize(key)+".json")
	buf, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, err
	}
	var entry Entry
	if err := json.Unmarshal(buf, &entry); err != nil {
		return time.Time{}, fmt.Errorf("parse cache entry: %w", err)
	}
	if err := json.Unmarshal(entry.Payload, out); err != nil {
		return time.Time{}, fmt.Errorf("parse cache payload: %w", err)
	}
	return entry.FetchedAt, nil
}

func sanitize(in string) string {
	out := make([]rune, 0, len(in))
	for _, r := range in {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			out = append(out, r)
			continue
		}
		out = append(out, '_')
	}
	if len(out) == 0 {
		return "default"
	}
	return string(out)
}
