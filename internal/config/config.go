package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type AuthType string

const (
	AuthPassword AuthType = "password"
	AuthKey      AuthType = "key"
	AuthAgent    AuthType = "agent"
)

type ForwardType string

const (
	ForwardLocal   ForwardType = "local"
	ForwardRemote  ForwardType = "remote"
	ForwardDynamic ForwardType = "dynamic"
)

type TunnelProfile struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	SSHHost     string      `json:"sshHost"`
	SSHPort     int         `json:"sshPort"`
	SSHUser     string      `json:"sshUser"`
	AuthType    AuthType    `json:"authType"`
	KeyFile     string      `json:"keyFile,omitempty"`
	JumpHost    string      `json:"jumpHost,omitempty"`
	JumpPort    int         `json:"jumpPort,omitempty"`
	JumpUser    string      `json:"jumpUser,omitempty"`
	ForwardType ForwardType `json:"forwardType"`
	LocalHost   string      `json:"localHost"`
	LocalPort   int         `json:"localPort"`
	RemoteHost  string      `json:"remoteHost"`
	RemotePort  int         `json:"remotePort"`
	AutoStart   bool        `json:"autoStart"`
	AutoReconn  bool        `json:"autoReconnect"`
	LazyConnect bool        `json:"lazyConnect"`
	IdleTimeout int         `json:"idleTimeout"`
	// KeepaliveInterval overrides the global keepalive (seconds); 0 = use global.
	KeepaliveInterval int       `json:"keepaliveInterval,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type AppSettings struct {
	KeepaliveInterval int  `json:"keepaliveInterval"`
	MinimizeToTray    bool `json:"minimizeToTray"`
	StartMinimized    bool `json:"startMinimized"`
	StartOnBoot       bool `json:"startOnBoot"`
	// CloseAction is what the window close (X) button does:
	// "ask" (default), "tray" (minimize to tray) or "exit".
	CloseAction string `json:"closeAction"`
}

// Close actions for AppSettings.CloseAction.
const (
	CloseAsk  = "ask"
	CloseTray = "tray"
	CloseExit = "exit"
)

// NormalizeCloseAction maps unknown/empty values to CloseAsk.
func NormalizeCloseAction(v string) string {
	switch v {
	case CloseTray, CloseExit:
		return v
	}
	return CloseAsk
}

type Config struct {
	Tunnels  []TunnelProfile `json:"tunnels"`
	Settings AppSettings     `json:"settings"`
}

type Manager struct {
	mu       sync.RWMutex
	config   Config
	filePath string
}

func NewManager() (*Manager, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return nil, err
	}

	filePath := filepath.Join(configDir, "sshtunnel.json")

	m := &Manager{
		filePath: filePath,
		config: Config{
			Tunnels: []TunnelProfile{},
			Settings: AppSettings{
				KeepaliveInterval: 60,
				MinimizeToTray:    true,
				StartMinimized:    false,
				StartOnBoot:       false,
				CloseAction:       CloseAsk,
			},
		},
	}

	if _, err := os.Stat(filePath); err == nil {
		if err := m.load(); err != nil {
			return nil, err
		}
	}

	return m, nil
}

func getConfigDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(configDir, "sshtunnel")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}

	return dir, nil
}

func (m *Manager) load() error {
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	return json.Unmarshal(data, &m.config)
}

func (m *Manager) Save() error {
	m.mu.RLock()
	data, err := json.MarshalIndent(m.config, "", "  ")
	m.mu.RUnlock()

	if err != nil {
		return err
	}

	return os.WriteFile(m.filePath, data, 0600)
}

func (m *Manager) GetTunnels() []TunnelProfile {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tunnels := make([]TunnelProfile, len(m.config.Tunnels))
	copy(tunnels, m.config.Tunnels)
	return tunnels
}

func (m *Manager) GetTunnel(id string) *TunnelProfile {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, t := range m.config.Tunnels {
		if t.ID == id {
			tunnel := t
			return &tunnel
		}
	}
	return nil
}

func (m *Manager) AddTunnel(t TunnelProfile) error {
	m.mu.Lock()
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
	m.config.Tunnels = append(m.config.Tunnels, t)
	m.mu.Unlock()

	return m.Save()
}

// AddTunnels appends several tunnels and saves once.
func (m *Manager) AddTunnels(ts []TunnelProfile) error {
	m.mu.Lock()
	now := time.Now()
	for _, t := range ts {
		t.CreatedAt = now
		t.UpdatedAt = now
		m.config.Tunnels = append(m.config.Tunnels, t)
	}
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) UpdateTunnel(t TunnelProfile) error {
	m.mu.Lock()
	for i, tunnel := range m.config.Tunnels {
		if tunnel.ID == t.ID {
			t.CreatedAt = tunnel.CreatedAt
			t.UpdatedAt = time.Now()
			m.config.Tunnels[i] = t
			break
		}
	}
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) DeleteTunnel(id string) error {
	m.mu.Lock()
	for i, t := range m.config.Tunnels {
		if t.ID == id {
			m.config.Tunnels = append(m.config.Tunnels[:i], m.config.Tunnels[i+1:]...)
			break
		}
	}
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) GetSettings() AppSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s := m.config.Settings
	s.CloseAction = NormalizeCloseAction(s.CloseAction)
	return s
}

func (m *Manager) UpdateSettings(s AppSettings) error {
	s.CloseAction = NormalizeCloseAction(s.CloseAction)
	m.mu.Lock()
	m.config.Settings = s
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) Export() ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	exportData := struct {
		Version string          `json:"version"`
		Tunnels []TunnelProfile `json:"tunnels"`
	}{
		Version: "1.0",
		Tunnels: m.config.Tunnels,
	}

	return json.MarshalIndent(exportData, "", "  ")
}

func (m *Manager) Import(data []byte) error {
	var importData struct {
		Version string          `json:"version"`
		Tunnels []TunnelProfile `json:"tunnels"`
	}

	if err := json.Unmarshal(data, &importData); err != nil {
		return err
	}

	m.mu.Lock()
	now := time.Now()
	for i := range importData.Tunnels {
		importData.Tunnels[i].CreatedAt = now
		importData.Tunnels[i].UpdatedAt = now
	}
	m.config.Tunnels = append(m.config.Tunnels, importData.Tunnels...)
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) GetConfigPath() string {
	return m.filePath
}
