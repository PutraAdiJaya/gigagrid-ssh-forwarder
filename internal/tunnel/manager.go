package tunnel

import (
	"fmt"
	"net"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"sshtunnel/internal/config"
	"sshtunnel/internal/keychain"
	"sshtunnel/internal/stats"
)

type HostKeyPrompt func(hostname string, remote string, keyType string, fingerprint string) (bool, bool)

type Manager struct {
	mu            sync.RWMutex
	tunnels       map[string]*Tunnel
	config        *config.Manager
	keychain      keychain.Keychain
	stats         *stats.Collector
	keepaliveInt  time.Duration
	hostKeyPrompt HostKeyPrompt
	trustedHosts  map[string]bool
}

func NewManager(cfg *config.Manager, kc keychain.Keychain, statsCollector *stats.Collector) *Manager {
	settings := cfg.GetSettings()
	return &Manager{
		tunnels:      make(map[string]*Tunnel),
		config:       cfg,
		keychain:     kc,
		stats:        statsCollector,
		keepaliveInt: time.Duration(settings.KeepaliveInterval) * time.Second,
		trustedHosts: make(map[string]bool),
	}
}

func (m *Manager) SetHostKeyPrompt(prompt HostKeyPrompt) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hostKeyPrompt = prompt
}

func (m *Manager) SetKeepaliveInterval(seconds int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.keepaliveInt = time.Duration(seconds) * time.Second
}

func (m *Manager) Start(id string) error {
	profile := m.config.GetTunnel(id)
	if profile == nil {
		return fmt.Errorf("tunnel not found: %s", id)
	}

	m.mu.Lock()
	if existing, ok := m.tunnels[id]; ok && existing.IsRunning() {
		m.mu.Unlock()
		return nil
	}

	keepalive := m.keepaliveInt
	if profile.KeepaliveInterval > 0 {
		keepalive = time.Duration(profile.KeepaliveInterval) * time.Second
	}

	tunnel := New(
		*profile,
		m.stats,
		m.getPassword,
		m.getPassphrase,
		m.hostKeyCallback,
		keepalive,
	)

	m.tunnels[id] = tunnel
	m.mu.Unlock()

	return tunnel.Start()
}

func (m *Manager) Stop(id string) error {
	m.mu.Lock()
	tunnel, ok := m.tunnels[id]
	m.mu.Unlock()

	if !ok {
		return nil
	}

	tunnel.Stop()
	return nil
}

func (m *Manager) StopAll() {
	m.mu.RLock()
	tunnels := make([]*Tunnel, 0, len(m.tunnels))
	for _, t := range m.tunnels {
		tunnels = append(tunnels, t)
	}
	m.mu.RUnlock()

	var wg sync.WaitGroup
	for _, t := range tunnels {
		wg.Add(1)
		go func(tunnel *Tunnel) {
			defer wg.Done()
			tunnel.Stop()
		}(t)
	}
	wg.Wait()
}

func (m *Manager) Restart(id string) error {
	if err := m.Stop(id); err != nil {
		return err
	}
	return m.Start(id)
}

func (m *Manager) IsRunning(id string) bool {
	m.mu.RLock()
	tunnel, ok := m.tunnels[id]
	m.mu.RUnlock()

	if !ok {
		return false
	}

	return tunnel.IsRunning()
}

func (m *Manager) GetStats(id string) stats.TunnelStats {
	return m.stats.Get(id)
}

func (m *Manager) GetAllStats() map[string]stats.TunnelStats {
	return m.stats.GetAll()
}

func (m *Manager) StartAutoStart() error {
	tunnels := m.config.GetTunnels()
	var errs []error

	for _, t := range tunnels {
		if t.AutoStart {
			if err := m.Start(t.ID); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", t.Name, err))
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("some tunnels failed to start: %v", errs)
	}
	return nil
}

func (m *Manager) SetPassword(tunnelID, password string) error {
	return m.keychain.Set(keychain.PasswordKey(tunnelID), password)
}

func (m *Manager) SetPassphrase(tunnelID, passphrase string) error {
	return m.keychain.Set(keychain.PassphraseKey(tunnelID), passphrase)
}

func (m *Manager) DeleteSecrets(tunnelID string) error {
	m.keychain.Delete(keychain.PasswordKey(tunnelID))
	m.keychain.Delete(keychain.PassphraseKey(tunnelID))
	return nil
}

func (m *Manager) getPassword(tunnelID string) (string, error) {
	return m.keychain.Get(keychain.PasswordKey(tunnelID))
}

func (m *Manager) getPassphrase(tunnelID string) (string, error) {
	return m.keychain.Get(keychain.PassphraseKey(tunnelID))
}

func (m *Manager) hostKeyCallback(hostname string, remote net.Addr, key ssh.PublicKey) error {
	hostKey := fmt.Sprintf("%s %s", hostname, remote.String())

	m.mu.RLock()
	trusted := m.trustedHosts[hostKey]
	prompt := m.hostKeyPrompt
	m.mu.RUnlock()

	if trusted {
		return nil
	}

	if prompt == nil {
		return nil
	}

	keyType := key.Type()
	fingerprint := ssh.FingerprintSHA256(key)

	accept, remember := prompt(hostname, remote.String(), keyType, fingerprint)
	if !accept {
		return fmt.Errorf("host key rejected by user")
	}

	if remember {
		m.mu.Lock()
		m.trustedHosts[hostKey] = true
		m.mu.Unlock()
	}

	return nil
}

func (m *Manager) TrustHost(hostname, remote string) {
	hostKey := fmt.Sprintf("%s %s", hostname, remote)
	m.mu.Lock()
	m.trustedHosts[hostKey] = true
	m.mu.Unlock()
}

func (m *Manager) RunningCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	count := 0
	for _, t := range m.tunnels {
		if t.IsRunning() {
			count++
		}
	}
	return count
}
