package sshcli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"sshtunnel/internal/config"
)

// Quoting styles for generated commands.
const (
	StylePOSIX   = "posix"   // bash, zsh, sh
	StyleWindows = "windows" // PowerShell / cmd
)

type connKey struct {
	host, user, key, jumpHost, jumpUser string
	port, jumpPort, keepalive           int
}

func keyOf(p config.TunnelProfile) connKey {
	k := connKey{host: strings.ToLower(p.SSHHost), user: p.SSHUser, port: normPort(p.SSHPort), keepalive: p.KeepaliveInterval}
	if p.AuthType == config.AuthKey {
		k.key = p.KeyFile
	}
	if p.JumpHost != "" {
		k.jumpHost, k.jumpUser, k.jumpPort = strings.ToLower(p.JumpHost), p.JumpUser, normPort(p.JumpPort)
	}
	return k
}

func normPort(p int) int {
	if p == 0 {
		return 22
	}
	return p
}

// GroupProfiles groups profiles that share the same SSH connection settings so
// they can be expressed as one ssh command / Host block. Order is preserved.
func GroupProfiles(ps []config.TunnelProfile) [][]config.TunnelProfile {
	var groups [][]config.TunnelProfile
	index := map[connKey]int{}
	for _, p := range ps {
		k := keyOf(p)
		if i, ok := index[k]; ok {
			groups[i] = append(groups[i], p)
			continue
		}
		index[k] = len(groups)
		groups = append(groups, []config.TunnelProfile{p})
	}
	return groups
}

func isLoopback(h string) bool {
	return h == "" || h == "127.0.0.1" || strings.EqualFold(h, "localhost")
}

func bracket(h string) string {
	if strings.Contains(h, ":") {
		return "[" + h + "]"
	}
	return h
}

func bindSpec(host string, port int) string {
	if isLoopback(host) {
		return strconv.Itoa(port)
	}
	return bracket(host) + ":" + strconv.Itoa(port)
}

// forwardArgs returns the flag and its value, e.g. ("-L", "15432:db:5432"),
// plus the ssh_config keyword and arguments.
func forwardArgs(p config.TunnelProfile) (flag, value, keyword, cfgValue string) {
	switch p.ForwardType {
	case config.ForwardDynamic:
		b := bindSpec(p.LocalHost, p.LocalPort)
		return "-D", b, "DynamicForward", b
	case config.ForwardRemote:
		b := bindSpec(p.RemoteHost, p.RemotePort)
		d := bracket(p.LocalHost) + ":" + strconv.Itoa(p.LocalPort)
		return "-R", b + ":" + d, "RemoteForward", b + " " + d
	default:
		b := bindSpec(p.LocalHost, p.LocalPort)
		d := bracket(p.RemoteHost) + ":" + strconv.Itoa(p.RemotePort)
		return "-L", b + ":" + d, "LocalForward", b + " " + d
	}
}

func jumpSpec(p config.TunnelProfile) string {
	s := ""
	if p.JumpUser != "" {
		s = p.JumpUser + "@"
	}
	if normPort(p.JumpPort) != 22 {
		return s + formatHostPort(p.JumpHost, p.JumpPort)
	}
	return s + p.JumpHost
}

var posixSafe = regexp.MustCompile(`^[A-Za-z0-9@%_+=:,./-]+$`)
var windowsSafe = regexp.MustCompile(`^[A-Za-z0-9@%_+=:,./\\-]+$`)

// Quote quotes a word for the given shell style.
func Quote(s, style string) string {
	if style == StyleWindows {
		if s != "" && windowsSafe.MatchString(s) {
			return s
		}
		return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	if s != "" && posixSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// CommandExport is one generated ssh command covering one or more tunnels.
type CommandExport struct {
	Names   []string `json:"names"`
	Command string   `json:"command"`
	Notes   []string `json:"notes"`
}

func notesFor(group []config.TunnelProfile) []string {
	notes := []string{}
	for _, p := range group {
		if p.AuthType == config.AuthPassword {
			notes = append(notes, "uses password authentication; ssh will prompt for it (passwords are never exported)")
			break
		}
	}
	return notes
}

// CommandArgs builds the argv for a group of profiles sharing one connection.
func CommandArgs(group []config.TunnelProfile) []string {
	p := group[0]
	args := []string{"ssh", "-N"}
	if normPort(p.SSHPort) != 22 {
		args = append(args, "-p", strconv.Itoa(p.SSHPort))
	}
	if p.AuthType == config.AuthKey && p.KeyFile != "" {
		args = append(args, "-i", p.KeyFile)
	}
	if p.JumpHost != "" {
		args = append(args, "-J", jumpSpec(p))
	}
	if p.KeepaliveInterval > 0 {
		args = append(args, "-o", "ServerAliveInterval="+strconv.Itoa(p.KeepaliveInterval))
	}
	for _, t := range group {
		flag, value, _, _ := forwardArgs(t)
		args = append(args, flag, value)
	}
	dest := p.SSHHost
	if p.SSHUser != "" {
		dest = p.SSHUser + "@" + dest
	}
	return append(args, dest)
}

// GenerateCommands returns one ssh command per distinct SSH connection.
func GenerateCommands(ps []config.TunnelProfile, style string) []CommandExport {
	out := []CommandExport{}
	for _, g := range GroupProfiles(ps) {
		args := CommandArgs(g)
		quoted := make([]string, len(args))
		for i, a := range args {
			quoted[i] = Quote(a, style)
		}
		names := make([]string, len(g))
		for i, p := range g {
			names[i] = p.Name
		}
		out = append(out, CommandExport{Names: names, Command: strings.Join(quoted, " "), Notes: notesFor(g)})
	}
	return out
}

// FormatCommands renders commands as text, optionally with # comments.
func FormatCommands(cmds []CommandExport, comments bool) string {
	var b strings.Builder
	for i, c := range cmds {
		if comments {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString("# " + strings.Join(c.Names, ", ") + "\n")
			for _, n := range c.Notes {
				b.WriteString("# note: " + n + "\n")
			}
		}
		b.WriteString(c.Command + "\n")
	}
	return b.String()
}

var aliasUnsafe = regexp.MustCompile(`[^a-z0-9._-]+`)

// SanitizeAlias turns a name into a valid, wildcard-free Host alias.
func SanitizeAlias(s string) string {
	s = aliasUnsafe.ReplaceAllString(strings.ToLower(s), "-")
	s = strings.Trim(s, "-.")
	if s == "" {
		return "tunnel"
	}
	return s
}

func configValue(s string) string {
	if strings.ContainsAny(s, " \t\"") {
		return `"` + strings.ReplaceAll(s, `"`, ``) + `"`
	}
	return s
}

// ConfigHost is a generated Host block.
type ConfigHost struct {
	Alias string   `json:"alias"`
	Names []string `json:"names"`
	Block string   `json:"block"`
}

// GenerateConfig builds ssh_config Host blocks. Aliases already present in
// taken (e.g. from the destination file) are avoided by adding a suffix.
func GenerateConfig(ps []config.TunnelProfile, taken map[string]bool) []ConfigHost {
	used := map[string]bool{}
	for k, v := range taken {
		used[strings.ToLower(k)] = v
	}
	out := []ConfigHost{}
	for _, g := range GroupProfiles(ps) {
		p := g[0]
		base := SanitizeAlias(p.SSHHost)
		if len(g) == 1 {
			base = SanitizeAlias(p.Name)
		}
		alias := base
		for n := 2; used[alias]; n++ {
			alias = fmt.Sprintf("%s-%d", base, n)
		}
		used[alias] = true

		names := make([]string, len(g))
		for i, t := range g {
			names[i] = t.Name
		}
		var b strings.Builder
		fmt.Fprintf(&b, "# %s\n", strings.Join(names, ", "))
		for _, n := range notesFor(g) {
			fmt.Fprintf(&b, "# note: %s\n", n)
		}
		fmt.Fprintf(&b, "Host %s\n", alias)
		fmt.Fprintf(&b, "    HostName %s\n", p.SSHHost)
		if p.SSHUser != "" {
			fmt.Fprintf(&b, "    User %s\n", configValue(p.SSHUser))
		}
		if normPort(p.SSHPort) != 22 {
			fmt.Fprintf(&b, "    Port %d\n", p.SSHPort)
		}
		if p.AuthType == config.AuthKey && p.KeyFile != "" {
			fmt.Fprintf(&b, "    IdentityFile %s\n", configValue(p.KeyFile))
		}
		if p.JumpHost != "" {
			fmt.Fprintf(&b, "    ProxyJump %s\n", jumpSpec(p))
		}
		if p.KeepaliveInterval > 0 {
			fmt.Fprintf(&b, "    ServerAliveInterval %d\n", p.KeepaliveInterval)
		}
		for _, t := range g {
			_, _, kw, v := forwardArgs(t)
			fmt.Fprintf(&b, "    %s %s\n", kw, v)
		}
		out = append(out, ConfigHost{Alias: alias, Names: names, Block: b.String()})
	}
	return out
}

// FormatConfig joins Host blocks with a header comment.
func FormatConfig(hosts []ConfigHost) string {
	var b strings.Builder
	b.WriteString("# Generated by SSH Tunnel Manager on " + time.Now().Format("2006-01-02 15:04") + "\n")
	b.WriteString("# Start with: ssh -N <alias>\n")
	for _, h := range hosts {
		b.WriteString("\n" + h.Block)
	}
	return b.String()
}

// DefaultConfigPath returns ~/.ssh/config (%USERPROFILE%\.ssh\config on Windows).
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".ssh", "config")
}

// LoadConfigFile parses the config at path. A missing file yields an empty config.
func LoadConfigFile(path string) (*SSHConfig, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &SSHConfig{}, nil
		}
		return nil, err
	}
	defer f.Close()
	return ParseConfig(f)
}

// BackupFile copies path to path.bak (or path.<timestamp>.bak when .bak
// already exists). It returns "" when path does not exist.
func BackupFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	backup := path + ".bak"
	if _, err := os.Stat(backup); err == nil {
		backup = fmt.Sprintf("%s.%s.bak", path, time.Now().Format("20060102-150405"))
	}
	if err := os.WriteFile(backup, data, 0600); err != nil {
		return "", err
	}
	return backup, nil
}

// WriteConfigFile writes content to path (creating parent dirs with 0700 and
// the file with 0600), backing up any existing file first. When appendMode is
// true the content is appended instead of replacing the file.
func WriteConfigFile(path, content string, appendMode bool) (string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", err
	}
	backup, err := BackupFile(path)
	if err != nil {
		return "", fmt.Errorf("backup failed, file not modified: %w", err)
	}
	if !appendMode {
		return backup, os.WriteFile(path, []byte(content), 0600)
	}
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return backup, err
	}
	prefix := ""
	if len(existing) > 0 {
		prefix = "\n"
		if !strings.HasSuffix(string(existing), "\n") {
			prefix = "\n\n"
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return backup, err
	}
	defer f.Close()
	_, err = f.WriteString(prefix + content)
	return backup, err
}
