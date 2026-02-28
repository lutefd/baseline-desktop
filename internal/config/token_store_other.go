//go:build !darwin

package config

import (
	"fmt"
	"os"
	"path/filepath"
)

type FileTokenStore struct {
	path string
}

func NewTokenStore() TokenStore {
	cfgDir, _ := os.UserConfigDir()
	return &FileTokenStore{path: filepath.Join(cfgDir, "baseline-desktop", "token")}
}

func (f *FileTokenStore) Save(token string) error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(f.path, []byte(token), 0o600); err != nil {
		return fmt.Errorf("save token: %w", err)
	}
	return nil
}

func (f *FileTokenStore) Load() (string, error) {
	buf, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrTokenNotFound
		}
		return "", err
	}
	return string(buf), nil
}

func (f *FileTokenStore) Delete() error {
	if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
