//go:build linux || (!windows && !darwin)

package keychain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type linuxKeychain struct {
	mu       sync.RWMutex
	filePath string
	secrets  map[string]string
}

func New() (Keychain, error) {
	return newLinuxKeychain()
}

func newLinuxKeychain() (*linuxKeychain, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	dir := filepath.Join(configDir, "sshtunnel")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	filePath := filepath.Join(dir, ".secrets")
	k := &linuxKeychain{
		filePath: filePath,
		secrets:  make(map[string]string),
	}

	if _, err := os.Stat(filePath); err == nil {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, err
		}
		if len(data) > 0 {
			if err := json.Unmarshal(data, &k.secrets); err != nil {
				return nil, err
			}
		}
	}

	return k, nil
}

func (k *linuxKeychain) save() error {
	data, err := json.Marshal(k.secrets)
	if err != nil {
		return err
	}
	return os.WriteFile(k.filePath, data, 0600)
}

func (k *linuxKeychain) Set(key, value string) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	k.secrets[key] = value
	return k.save()
}

func (k *linuxKeychain) Get(key string) (string, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()

	value, ok := k.secrets[key]
	if !ok {
		return "", os.ErrNotExist
	}
	return value, nil
}

func (k *linuxKeychain) Delete(key string) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	delete(k.secrets, key)
	return k.save()
}
