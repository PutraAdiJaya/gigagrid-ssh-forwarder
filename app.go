package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"sshtunnel/internal/config"
	"sshtunnel/internal/keychain"
	"sshtunnel/internal/stats"
	"sshtunnel/internal/tunnel"
)

type App struct {
	// unsaved is true while a dialog in the UI holds unsaved input.
	unsaved atomic.Bool
	// quitConfirmed lets the next window close through after the user chose
	// "Discard & quit".
	quitConfirmed atomic.Bool
	// hidden is true while the window is hidden in the system tray.
	hidden atomic.Bool
	tray   trayState

	ctx            context.Context
	configMgr      *config.Manager
	keychain       keychain.Keychain
	statsCollector *stats.Collector
	tunnelMgr      *tunnel.Manager
}

func NewApp() *App {
	a := &App{}
	// Load the config early so main() can honour "Start minimized".
	if mgr, err := config.NewManager(); err == nil {
		a.configMgr = mgr
	}
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	var err error
	if a.configMgr == nil {
		a.configMgr, err = config.NewManager()
		if err != nil {
			runtime.LogError(ctx, fmt.Sprintf("Failed to init config: %v", err))
		}
	}

	a.keychain, err = keychain.New()
	if err != nil {
		runtime.LogWarning(ctx, fmt.Sprintf("Keychain not available: %v", err))
	}

	a.statsCollector = stats.NewCollector()
	a.tunnelMgr = tunnel.NewManager(a.configMgr, a.keychain, a.statsCollector)

	a.tunnelMgr.SetHostKeyPrompt(func(hostname, remote, keyType, fingerprint string) (bool, bool) {
		result, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
			Type:    runtime.QuestionDialog,
			Title:   "Unknown Host Key",
			Message: fmt.Sprintf("The authenticity of host '%s' can't be established.\n\n%s key fingerprint is:\n%s\n\nDo you want to continue connecting?", hostname, keyType, fingerprint),
			Buttons: []string{"Yes", "No"},
		})
		if err != nil {
			return false, false
		}
		return result == "Yes", true
	})

	a.tunnelMgr.StartAutoStart()

	a.startTray()
	if a.startHidden() {
		a.hidden.Store(true)
		// Safety net: if the tray could not be created the window must not
		// stay invisible.
		go func() {
			time.Sleep(3 * time.Second)
			if !a.tray.ready.Load() {
				a.ShowWindow()
			}
		}()
	}

	go a.emitStatsLoop()
}

func (a *App) shutdown(ctx context.Context) {
	if a.tunnelMgr != nil {
		a.tunnelMgr.StopAll()
	}
	a.stopTray()
}

func (a *App) emitStatsLoop() {
	for {
		select {
		case <-a.ctx.Done():
			return
		default:
			a.windowTick()
			// No UI updates while hidden in the tray: saves CPU.
			if !a.hidden.Load() {
				allStats := a.tunnelMgr.GetAllStats()
				runtime.EventsEmit(a.ctx, "stats:update", allStats)
			}

			// Previously this used a helper that returned immediately, which
			// made the loop spin and burn a full CPU core.
			select {
			case <-a.ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}
}

type TunnelProfileInput struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	SSHHost     string `json:"sshHost"`
	SSHPort     int    `json:"sshPort"`
	SSHUser     string `json:"sshUser"`
	AuthType    string `json:"authType"`
	KeyFile     string `json:"keyFile,omitempty"`
	Password    string `json:"password,omitempty"`
	Passphrase  string `json:"passphrase,omitempty"`
	JumpHost    string `json:"jumpHost,omitempty"`
	JumpPort    int    `json:"jumpPort,omitempty"`
	JumpUser    string `json:"jumpUser,omitempty"`
	ForwardType string `json:"forwardType"`
	LocalHost   string `json:"localHost"`
	LocalPort   int    `json:"localPort"`
	RemoteHost  string `json:"remoteHost"`
	RemotePort  int    `json:"remotePort"`
	AutoStart   bool   `json:"autoStart"`
	AutoReconn  bool   `json:"autoReconnect"`
	LazyConnect bool   `json:"lazyConnect"`
	IdleTimeout int    `json:"idleTimeout"`
	Keepalive   int    `json:"keepaliveInterval"`
}

func (a *App) GetTunnels() []config.TunnelProfile {
	return a.configMgr.GetTunnels()
}

func (a *App) GetTunnel(id string) *config.TunnelProfile {
	return a.configMgr.GetTunnel(id)
}

func (a *App) CreateTunnel(input TunnelProfileInput) (string, error) {
	id := uuid.New().String()

	profile := config.TunnelProfile{
		ID:          id,
		Name:        input.Name,
		SSHHost:     input.SSHHost,
		SSHPort:     input.SSHPort,
		SSHUser:     input.SSHUser,
		AuthType:    config.AuthType(input.AuthType),
		KeyFile:     input.KeyFile,
		JumpHost:    input.JumpHost,
		JumpPort:    input.JumpPort,
		JumpUser:    input.JumpUser,
		ForwardType: config.ForwardType(input.ForwardType),
		LocalHost:   input.LocalHost,
		LocalPort:   input.LocalPort,
		RemoteHost:  input.RemoteHost,
		RemotePort:  input.RemotePort,
		AutoStart:   input.AutoStart,
		AutoReconn:  input.AutoReconn,
		LazyConnect: input.LazyConnect,
		IdleTimeout: input.IdleTimeout,

		KeepaliveInterval: input.Keepalive,
	}

	if err := a.configMgr.AddTunnel(profile); err != nil {
		return "", err
	}

	if input.Password != "" {
		a.tunnelMgr.SetPassword(id, input.Password)
	}
	if input.Passphrase != "" {
		a.tunnelMgr.SetPassphrase(id, input.Passphrase)
	}

	return id, nil
}

func (a *App) UpdateTunnel(input TunnelProfileInput) error {
	profile := config.TunnelProfile{
		ID:          input.ID,
		Name:        input.Name,
		SSHHost:     input.SSHHost,
		SSHPort:     input.SSHPort,
		SSHUser:     input.SSHUser,
		AuthType:    config.AuthType(input.AuthType),
		KeyFile:     input.KeyFile,
		JumpHost:    input.JumpHost,
		JumpPort:    input.JumpPort,
		JumpUser:    input.JumpUser,
		ForwardType: config.ForwardType(input.ForwardType),
		LocalHost:   input.LocalHost,
		LocalPort:   input.LocalPort,
		RemoteHost:  input.RemoteHost,
		RemotePort:  input.RemotePort,
		AutoStart:   input.AutoStart,
		AutoReconn:  input.AutoReconn,
		LazyConnect: input.LazyConnect,
		IdleTimeout: input.IdleTimeout,

		KeepaliveInterval: input.Keepalive,
	}

	if err := a.configMgr.UpdateTunnel(profile); err != nil {
		return err
	}

	if input.Password != "" {
		a.tunnelMgr.SetPassword(input.ID, input.Password)
	}
	if input.Passphrase != "" {
		a.tunnelMgr.SetPassphrase(input.ID, input.Passphrase)
	}

	return nil
}

func (a *App) DeleteTunnel(id string) error {
	a.tunnelMgr.Stop(id)
	a.tunnelMgr.DeleteSecrets(id)
	a.statsCollector.Delete(id)
	return a.configMgr.DeleteTunnel(id)
}

func (a *App) StartTunnel(id string) error {
	return a.tunnelMgr.Start(id)
}

func (a *App) StopTunnel(id string) error {
	return a.tunnelMgr.Stop(id)
}

func (a *App) RestartTunnel(id string) error {
	return a.tunnelMgr.Restart(id)
}

func (a *App) StartAllTunnels() error {
	tunnels := a.configMgr.GetTunnels()
	for _, t := range tunnels {
		if err := a.tunnelMgr.Start(t.ID); err != nil {
			runtime.LogError(a.ctx, fmt.Sprintf("Failed to start %s: %v", t.Name, err))
		}
	}
	return nil
}

func (a *App) StopAllTunnels() {
	a.tunnelMgr.StopAll()
}

func (a *App) GetTunnelStats(id string) stats.TunnelStats {
	return a.statsCollector.Get(id)
}

func (a *App) GetAllStats() map[string]stats.TunnelStats {
	return a.statsCollector.GetAll()
}

func (a *App) IsRunning(id string) bool {
	return a.tunnelMgr.IsRunning(id)
}

func (a *App) RunningCount() int {
	return a.tunnelMgr.RunningCount()
}

func (a *App) GetPortPresets() []config.PortPreset {
	return config.GetPortPresets()
}

func (a *App) GetSettings() config.AppSettings {
	return a.configMgr.GetSettings()
}

func (a *App) UpdateSettings(settings config.AppSettings) error {
	a.tunnelMgr.SetKeepaliveInterval(settings.KeepaliveInterval)
	return a.configMgr.UpdateSettings(settings)
}

func (a *App) ExportTunnels() (string, error) {
	data, err := a.configMgr.Export()
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (a *App) ImportTunnels(data string) error {
	return a.configMgr.Import([]byte(data))
}

func (a *App) SelectKeyFile() (string, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select SSH Key File",
		Filters: []runtime.FileFilter{
			{DisplayName: "All Files", Pattern: "*"},
		},
	})
	return file, err
}

// SaveExportFile asks for a destination and writes the JSON backup. It
// returns the chosen path, or "" if the user cancelled.
func (a *App) SaveExportFile(content string) (string, error) {
	file, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export Tunnels",
		DefaultFilename: "tunnels-export.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
		},
	})
	if err != nil || file == "" {
		return "", err
	}

	if err := writeFile(file, []byte(content)); err != nil {
		return "", err
	}
	return file, nil
}

func (a *App) LoadImportFile() (string, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Import Tunnels",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
		},
	})
	if err != nil || file == "" {
		return "", err
	}

	data, err := readFile(file)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (a *App) GetConfigPath() string {
	return a.configMgr.GetConfigPath()
}
