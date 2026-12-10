package main

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"sshtunnel/internal/config"
	"sshtunnel/internal/sshcli"
)

// ExportResult is returned to the UI by the export helpers.
type ExportResult struct {
	Text     string                 `json:"text"`
	Count    int                    `json:"count"`
	Path     string                 `json:"path,omitempty"`
	Backup   string                 `json:"backup,omitempty"`
	Aliases  []string               `json:"aliases"`
	Commands []sshcli.CommandExport `json:"commands"`
}

func profileOptions() sshcli.ProfileOptions {
	opts := sshcli.ProfileOptions{}
	if u, err := user.Current(); err == nil {
		name := u.Username
		// Windows returns DOMAIN\\user
		if i := strings.LastIndexAny(name, `\\`); i >= 0 {
			name = name[i+1:]
		}
		opts.DefaultUser = name
	}
	opts.HomeDir, _ = os.UserHomeDir()
	return opts
}

// DefaultSSHConfigPath returns the per-OS default OpenSSH client config path.
func (a *App) DefaultSSHConfigPath() string {
	return sshcli.DefaultConfigPath()
}

// ParseSSHCommands parses one or more pasted ssh command lines into an import
// preview. Host aliases are resolved against the default ~/.ssh/config.
func (a *App) ParseSSHCommands(text string) sshcli.Preview {
	opts := profileOptions()
	if cfg, err := sshcli.LoadConfigFile(sshcli.DefaultConfigPath()); err == nil {
		opts.Config = cfg
	}
	return sshcli.PreviewCommands(text, opts, a.configMgr.GetTunnels())
}

// ParseSSHConfigFile parses an OpenSSH config file (empty path = default).
func (a *App) ParseSSHConfigFile(path string) (sshcli.Preview, error) {
	if path == "" {
		path = sshcli.DefaultConfigPath()
	}
	f, err := os.Open(path)
	if err != nil {
		return sshcli.Preview{}, fmt.Errorf("cannot open %s: %w", path, err)
	}
	defer f.Close()
	cfg, err := sshcli.ParseConfig(f)
	if err != nil {
		return sshcli.Preview{}, err
	}
	return sshcli.PreviewConfig(cfg, path, profileOptions(), a.configMgr.GetTunnels()), nil
}

func sshDir() string {
	return filepath.Dir(sshcli.DefaultConfigPath())
}

// SelectSSHConfigFile lets the user choose an existing ssh config file.
func (a *App) SelectSSHConfigFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Select OpenSSH config file",
		DefaultDirectory: sshDir(),
		ShowHiddenFiles:  true,
		Filters:          []runtime.FileFilter{{DisplayName: "All Files", Pattern: "*"}},
	})
}

// ImportProfiles creates tunnels from previewed candidates. Secrets are never
// imported; new IDs are assigned.
func (a *App) ImportProfiles(profiles []config.TunnelProfile) (int, error) {
	if len(profiles) == 0 {
		return 0, nil
	}
	out := make([]config.TunnelProfile, 0, len(profiles))
	for _, p := range profiles {
		p.ID = uuid.New().String()
		if p.Name == "" {
			p.Name = p.SSHHost
		}
		if p.SSHPort == 0 {
			p.SSHPort = 22
		}
		if p.JumpHost != "" && p.JumpPort == 0 {
			p.JumpPort = 22
		}
		if p.AuthType == "" {
			p.AuthType = config.AuthAgent
		}
		out = append(out, p)
	}
	if err := a.configMgr.AddTunnels(out); err != nil {
		return 0, err
	}
	return len(out), nil
}

func (a *App) selectProfiles(ids []string) []config.TunnelProfile {
	all := a.configMgr.GetTunnels()
	if len(ids) == 0 {
		return all
	}
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []config.TunnelProfile
	for _, t := range all {
		if want[t.ID] {
			out = append(out, t)
		}
	}
	return out
}

// ExportSSHCommands generates ssh -N commands for the given tunnels (all when
// ids is empty). style is "posix" or "windows". Passwords are never included.
func (a *App) ExportSSHCommands(ids []string, style string, comments bool) ExportResult {
	ps := a.selectProfiles(ids)
	cmds := sshcli.GenerateCommands(ps, style)
	return ExportResult{Text: sshcli.FormatCommands(cmds, comments), Count: len(ps), Commands: cmds, Aliases: []string{}}
}

func (a *App) buildConfig(ids []string, target string) (ExportResult, error) {
	ps := a.selectProfiles(ids)
	taken := map[string]bool{}
	if target != "" {
		cfg, err := sshcli.LoadConfigFile(target)
		if err != nil {
			return ExportResult{}, err
		}
		taken = cfg.ExistingAliases()
	}
	hosts := sshcli.GenerateConfig(ps, taken)
	aliases := make([]string, len(hosts))
	for i, h := range hosts {
		aliases[i] = h.Alias
	}
	return ExportResult{Text: sshcli.FormatConfig(hosts), Count: len(ps), Aliases: aliases, Commands: []sshcli.CommandExport{}}, nil
}

// ExportSSHConfig generates OpenSSH config Host blocks. Aliases already used
// in the default ~/.ssh/config get a numeric suffix.
func (a *App) ExportSSHConfig(ids []string) (ExportResult, error) {
	return a.buildConfig(ids, sshcli.DefaultConfigPath())
}

// SaveSSHConfigAs writes the generated config to a file chosen by the user.
// An existing file is backed up to <file>.bak first.
func (a *App) SaveSSHConfigAs(ids []string) (ExportResult, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            "Save SSH config",
		DefaultDirectory: sshDir(),
		DefaultFilename:  "tunnels.conf",
		ShowHiddenFiles:  true,
	})
	if err != nil || path == "" {
		return ExportResult{}, err
	}
	res, err := a.buildConfig(ids, "")
	if err != nil {
		return res, err
	}
	res.Path = path
	res.Backup, err = sshcli.WriteConfigFile(path, res.Text, false)
	return res, err
}

// AppendSSHConfig appends the generated Host blocks to path (default
// ~/.ssh/config), backing the file up to <file>.bak first and avoiding
// aliases that already exist in it.
func (a *App) AppendSSHConfig(ids []string, path string) (ExportResult, error) {
	if path == "" {
		path = sshcli.DefaultConfigPath()
	}
	res, err := a.buildConfig(ids, path)
	if err != nil {
		return res, err
	}
	res.Path = path
	res.Backup, err = sshcli.WriteConfigFile(path, res.Text, true)
	return res, err
}

// CopyToClipboard puts text on the system clipboard.
func (a *App) CopyToClipboard(text string) error {
	return runtime.ClipboardSetText(a.ctx, text)
}
