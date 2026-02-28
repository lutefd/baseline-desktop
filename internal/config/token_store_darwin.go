//go:build darwin

package config

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

const (
	serviceName = "baseline-desktop"
	accountName = "api-token"
)

type KeychainTokenStore struct{}

func NewTokenStore() TokenStore {
	return &KeychainTokenStore{}
}

func (k *KeychainTokenStore) Save(token string) error {
	cmd := exec.Command(
		"security", "add-generic-password", "-U",
		"-s", serviceName,
		"-a", accountName,
		"-w", token,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("save token in keychain: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (k *KeychainTokenStore) Load() (string, error) {
	cmd := exec.Command("security", "find-generic-password", "-s", serviceName, "-a", accountName, "-w")
	out, err := cmd.CombinedOutput()
	if err != nil {
		if bytes.Contains(out, []byte("could not be found")) {
			return "", ErrTokenNotFound
		}
		return "", fmt.Errorf("load token from keychain: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (k *KeychainTokenStore) Delete() error {
	cmd := exec.Command("security", "delete-generic-password", "-s", serviceName, "-a", accountName)
	if out, err := cmd.CombinedOutput(); err != nil {
		if strings.Contains(string(out), "could not be found") {
			return nil
		}
		return fmt.Errorf("delete token from keychain: %w", err)
	}
	return nil
}
