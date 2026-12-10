package keychain

import (
	"errors"
)

const serviceName = "sshtunnel"

var ErrNotSupported = errors.New("keychain not supported on this platform")

type Keychain interface {
	Set(key, value string) error
	Get(key string) (string, error)
	Delete(key string) error
}

func PasswordKey(tunnelID string) string {
	return "password:" + tunnelID
}

func PassphraseKey(tunnelID string) string {
	return "passphrase:" + tunnelID
}
