package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTunnelProfile(t *testing.T) {
	profile := TunnelProfile{
		ID:          "test-123",
		Name:        "Test Tunnel",
		SSHHost:     "example.com",
		SSHPort:     22,
		SSHUser:     "ubuntu",
		AuthType:    AuthKey,
		KeyFile:     "/home/user/.ssh/id_rsa",
		ForwardType: ForwardLocal,
		LocalHost:   "127.0.0.1",
		LocalPort:   15432,
		RemoteHost:  "db.internal",
		RemotePort:  5432,
		AutoStart:   true,
		AutoReconn:  true,
		LazyConnect: false,
		IdleTimeout: 10,
	}

	if profile.ID != "test-123" {
		t.Errorf("Expected ID 'test-123', got '%s'", profile.ID)
	}

	if profile.AuthType != AuthKey {
		t.Errorf("Expected AuthType 'key', got '%s'", profile.AuthType)
	}

	if profile.ForwardType != ForwardLocal {
		t.Errorf("Expected ForwardType 'local', got '%s'", profile.ForwardType)
	}
}

func TestManagerCRUD(t *testing.T) {
	tempDir := t.TempDir()
	oldConfigDir := os.Getenv("XDG_CONFIG_HOME")
	os.Setenv("XDG_CONFIG_HOME", tempDir)
	defer os.Setenv("XDG_CONFIG_HOME", oldConfigDir)

	os.MkdirAll(filepath.Join(tempDir, "sshtunnel"), 0700)

	mgr := &Manager{
		filePath: filepath.Join(tempDir, "sshtunnel", "test-config.json"),
		config: Config{
			Tunnels: []TunnelProfile{},
			Settings: AppSettings{
				KeepaliveInterval: 60,
			},
		},
	}

	profile := TunnelProfile{
		ID:          "tunnel-1",
		Name:        "Test DB",
		SSHHost:     "bastion.example.com",
		SSHPort:     22,
		SSHUser:     "admin",
		AuthType:    AuthPassword,
		ForwardType: ForwardLocal,
		LocalHost:   "127.0.0.1",
		LocalPort:   15432,
		RemoteHost:  "db.internal",
		RemotePort:  5432,
	}

	err := mgr.AddTunnel(profile)
	if err != nil {
		t.Fatalf("Failed to add tunnel: %v", err)
	}

	tunnels := mgr.GetTunnels()
	if len(tunnels) != 1 {
		t.Fatalf("Expected 1 tunnel, got %d", len(tunnels))
	}

	if tunnels[0].Name != "Test DB" {
		t.Errorf("Expected name 'Test DB', got '%s'", tunnels[0].Name)
	}

	retrieved := mgr.GetTunnel("tunnel-1")
	if retrieved == nil {
		t.Fatal("Expected to retrieve tunnel by ID")
	}

	if retrieved.SSHHost != "bastion.example.com" {
		t.Errorf("Expected SSHHost 'bastion.example.com', got '%s'", retrieved.SSHHost)
	}

	profile.Name = "Updated DB"
	err = mgr.UpdateTunnel(profile)
	if err != nil {
		t.Fatalf("Failed to update tunnel: %v", err)
	}

	updated := mgr.GetTunnel("tunnel-1")
	if updated.Name != "Updated DB" {
		t.Errorf("Expected name 'Updated DB', got '%s'", updated.Name)
	}

	err = mgr.DeleteTunnel("tunnel-1")
	if err != nil {
		t.Fatalf("Failed to delete tunnel: %v", err)
	}

	tunnels = mgr.GetTunnels()
	if len(tunnels) != 0 {
		t.Fatalf("Expected 0 tunnels after delete, got %d", len(tunnels))
	}
}

func TestSettings(t *testing.T) {
	tempDir := t.TempDir()

	mgr := &Manager{
		filePath: filepath.Join(tempDir, "config.json"),
		config: Config{
			Tunnels: []TunnelProfile{},
			Settings: AppSettings{
				KeepaliveInterval: 60,
				MinimizeToTray:    true,
			},
		},
	}

	settings := mgr.GetSettings()
	if settings.KeepaliveInterval != 60 {
		t.Errorf("Expected KeepaliveInterval 60, got %d", settings.KeepaliveInterval)
	}

	newSettings := AppSettings{
		KeepaliveInterval: 30,
		MinimizeToTray:    false,
		StartMinimized:    true,
	}

	err := mgr.UpdateSettings(newSettings)
	if err != nil {
		t.Fatalf("Failed to update settings: %v", err)
	}

	updated := mgr.GetSettings()
	if updated.KeepaliveInterval != 30 {
		t.Errorf("Expected KeepaliveInterval 30, got %d", updated.KeepaliveInterval)
	}
	if updated.MinimizeToTray != false {
		t.Error("Expected MinimizeToTray false")
	}
}

func TestExportImport(t *testing.T) {
	tempDir := t.TempDir()

	mgr := &Manager{
		filePath: filepath.Join(tempDir, "config.json"),
		config: Config{
			Tunnels: []TunnelProfile{
				{
					ID:          "export-1",
					Name:        "Export Test",
					SSHHost:     "host1.example.com",
					SSHPort:     22,
					SSHUser:     "user1",
					AuthType:    AuthKey,
					ForwardType: ForwardLocal,
					LocalHost:   "127.0.0.1",
					LocalPort:   10001,
					RemoteHost:  "remote1",
					RemotePort:  5432,
				},
				{
					ID:          "export-2",
					Name:        "Export Test 2",
					SSHHost:     "host2.example.com",
					SSHPort:     2222,
					SSHUser:     "user2",
					AuthType:    AuthAgent,
					ForwardType: ForwardDynamic,
					LocalHost:   "127.0.0.1",
					LocalPort:   1080,
				},
			},
			Settings: AppSettings{KeepaliveInterval: 60},
		},
	}

	data, err := mgr.Export()
	if err != nil {
		t.Fatalf("Failed to export: %v", err)
	}

	var exported struct {
		Version string          `json:"version"`
		Tunnels []TunnelProfile `json:"tunnels"`
	}
	err = json.Unmarshal(data, &exported)
	if err != nil {
		t.Fatalf("Failed to parse export: %v", err)
	}

	if exported.Version != "1.0" {
		t.Errorf("Expected version '1.0', got '%s'", exported.Version)
	}

	if len(exported.Tunnels) != 2 {
		t.Errorf("Expected 2 tunnels in export, got %d", len(exported.Tunnels))
	}

	newMgr := &Manager{
		filePath: filepath.Join(tempDir, "config2.json"),
		config: Config{
			Tunnels:  []TunnelProfile{},
			Settings: AppSettings{KeepaliveInterval: 60},
		},
	}

	err = newMgr.Import(data)
	if err != nil {
		t.Fatalf("Failed to import: %v", err)
	}

	tunnels := newMgr.GetTunnels()
	if len(tunnels) != 2 {
		t.Errorf("Expected 2 tunnels after import, got %d", len(tunnels))
	}
}

func TestPortPresets(t *testing.T) {
	presets := GetPortPresets()

	if len(presets) == 0 {
		t.Fatal("Expected port presets to be non-empty")
	}

	var pgPreset *PortPreset
	for _, p := range presets {
		if p.Name == "PostgreSQL" {
			pgPreset = &p
			break
		}
	}

	if pgPreset == nil {
		t.Fatal("PostgreSQL preset not found")
	}

	if pgPreset.Port != 5432 {
		t.Errorf("Expected PostgreSQL port 5432, got %d", pgPreset.Port)
	}

	var mysqlPreset *PortPreset
	for _, p := range presets {
		if p.Name == "MySQL/MariaDB" {
			mysqlPreset = &p
			break
		}
	}

	if mysqlPreset == nil {
		t.Fatal("MySQL preset not found")
	}

	if mysqlPreset.Port != 3306 {
		t.Errorf("Expected MySQL port 3306, got %d", mysqlPreset.Port)
	}
}

func TestTimestamps(t *testing.T) {
	tempDir := t.TempDir()

	mgr := &Manager{
		filePath: filepath.Join(tempDir, "config.json"),
		config: Config{
			Tunnels:  []TunnelProfile{},
			Settings: AppSettings{KeepaliveInterval: 60},
		},
	}

	before := time.Now()

	profile := TunnelProfile{
		ID:          "ts-test",
		Name:        "Timestamp Test",
		SSHHost:     "host.example.com",
		SSHPort:     22,
		SSHUser:     "user",
		AuthType:    AuthKey,
		ForwardType: ForwardLocal,
		LocalHost:   "127.0.0.1",
		LocalPort:   10000,
		RemoteHost:  "remote",
		RemotePort:  5432,
	}

	mgr.AddTunnel(profile)

	retrieved := mgr.GetTunnel("ts-test")
	if retrieved.CreatedAt.Before(before) {
		t.Error("CreatedAt should be after test start")
	}

	time.Sleep(10 * time.Millisecond)

	profile.Name = "Updated"
	mgr.UpdateTunnel(profile)

	updated := mgr.GetTunnel("ts-test")
	if !updated.UpdatedAt.After(updated.CreatedAt) {
		t.Error("UpdatedAt should be after CreatedAt")
	}
}

func TestCloseActionNormalized(t *testing.T) {
	for in, want := range map[string]string{"": CloseAsk, "ask": CloseAsk, "tray": CloseTray, "exit": CloseExit, "bogus": CloseAsk} {
		if got := NormalizeCloseAction(in); got != want {
			t.Errorf("NormalizeCloseAction(%q) = %q, want %q", in, got, want)
		}
	}
	m := &Manager{filePath: filepath.Join(t.TempDir(), "c.json")}
	if err := m.UpdateSettings(AppSettings{KeepaliveInterval: 60, CloseAction: "weird"}); err != nil {
		t.Fatal(err)
	}
	if got := m.GetSettings().CloseAction; got != CloseAsk {
		t.Errorf("stored close action = %q", got)
	}
	if err := m.UpdateSettings(AppSettings{KeepaliveInterval: 60, CloseAction: CloseTray}); err != nil {
		t.Fatal(err)
	}
	if got := m.GetSettings().CloseAction; got != CloseTray {
		t.Errorf("stored close action = %q", got)
	}
}
