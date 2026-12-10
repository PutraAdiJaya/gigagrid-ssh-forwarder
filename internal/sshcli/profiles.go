package sshcli

import (
	"fmt"
	"path/filepath"
	"strings"

	"sshtunnel/internal/config"
)

// ProfileOptions controls conversion from HostSpec to tunnel profiles.
type ProfileOptions struct {
	// DefaultUser is used when no user was specified (OpenSSH uses the local user).
	DefaultUser string
	// HomeDir is used to expand ~ and %d in IdentityFile.
	HomeDir string
	// Config, when set, is used to resolve host aliases used in commands and
	// ProxyJump hops.
	Config *SSHConfig
}

// ExpandPath expands a leading ~ and the %d token to home.
func ExpandPath(p, home string) string {
	if home == "" || p == "" {
		return p
	}
	p = strings.ReplaceAll(p, "%d", home)
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		return filepath.Join(home, filepath.FromSlash(p[2:]))
	}
	return p
}

// ToProfiles converts a host spec into one tunnel profile per forward. The
// returned profiles have no ID and no secrets.
func ToProfiles(spec HostSpec, opts ProfileOptions) ([]config.TunnelProfile, []string) {
	var warnings []string
	if opts.Config != nil && opts.Config.HasHost(spec.Alias) {
		resolved := opts.Config.Resolve(spec.Alias)
		spec.mergeConnection(resolved)
	}

	host := spec.Alias
	if spec.isSet("hostname") && spec.HostName != "" {
		host = spec.HostName
	}
	user := spec.User
	if user == "" {
		user = opts.DefaultUser
		if user != "" {
			warnings = append(warnings, fmt.Sprintf("no user given, using %q", user))
		}
	}
	port := spec.Port
	if port == 0 {
		port = 22
	}

	base := config.TunnelProfile{
		SSHHost:           host,
		SSHPort:           port,
		SSHUser:           user,
		AuthType:          config.AuthAgent,
		AutoReconn:        true,
		KeepaliveInterval: spec.ServerAliveInterval,
	}
	if spec.IdentityFile != "" {
		base.AuthType = config.AuthKey
		base.KeyFile = ExpandPath(spec.IdentityFile, opts.HomeDir)
	}

	if spec.ProxyJump != "" {
		hops, err := ParseJump(spec.ProxyJump)
		if err != nil {
			warnings = append(warnings, err.Error())
		} else if len(hops) > 0 {
			if len(hops) > 1 {
				warnings = append(warnings, fmt.Sprintf("multi-hop ProxyJump %q: only the first hop (%s) is used", spec.ProxyJump, hops[0].Host))
			}
			j := hops[0]
			jumpHost, jumpUser, jumpPort := j.Host, j.User, j.Port
			if opts.Config != nil && opts.Config.HasHost(j.Host) {
				r := opts.Config.Resolve(j.Host)
				if r.HostName != "" {
					jumpHost = r.HostName
				}
				if jumpUser == "" {
					jumpUser = r.User
				}
				if jumpPort == 0 {
					jumpPort = r.Port
				}
			}
			if jumpPort == 0 {
				jumpPort = 22
			}
			base.JumpHost, base.JumpUser, base.JumpPort = jumpHost, jumpUser, jumpPort
		}
	}

	if len(spec.Forwards) == 0 {
		warnings = append(warnings, "no port forwards (-L/-R/-D or LocalForward/RemoteForward/DynamicForward) found")
	}

	var profiles []config.TunnelProfile
	for _, f := range spec.Forwards {
		p := base
		p.ForwardType = f.Type
		switch f.Type {
		case config.ForwardLocal, config.ForwardDynamic:
			p.LocalHost, p.LocalPort = f.BindHost, f.BindPort
			p.RemoteHost, p.RemotePort = f.DestHost, f.DestPort
		case config.ForwardRemote:
			p.RemoteHost, p.RemotePort = f.BindHost, f.BindPort
			p.LocalHost, p.LocalPort = f.DestHost, f.DestPort
		}
		p.Name = profileName(spec.Alias, f)
		profiles = append(profiles, p)
	}
	return profiles, append(append([]string{}, spec.Warnings...), warnings...)
}

func presetName(port int) string {
	for _, p := range config.GetPortPresets() {
		if p.Port == port {
			return p.Name
		}
	}
	return ""
}

func profileName(alias string, f Forward) string {
	switch f.Type {
	case config.ForwardDynamic:
		return fmt.Sprintf("SOCKS :%d (%s)", f.BindPort, alias)
	case config.ForwardRemote:
		return fmt.Sprintf("Remote :%d → %s:%d (%s)", f.BindPort, f.DestHost, f.DestPort, alias)
	default:
		if n := presetName(f.DestPort); n != "" {
			return fmt.Sprintf("%s %s (%s)", n, f.DestHost, alias)
		}
		return fmt.Sprintf("%s:%d (%s)", f.DestHost, f.DestPort, alias)
	}
}

// Candidate is one importable tunnel shown in the preview.
type Candidate struct {
	Key       string               `json:"key"`
	Source    string               `json:"source"`
	Profile   config.TunnelProfile `json:"profile"`
	Warnings  []string             `json:"warnings"`
	Duplicate bool                 `json:"duplicate"`
}

// Preview is the result of parsing commands or a config file.
type Preview struct {
	Source     string      `json:"source"`
	Candidates []Candidate `json:"candidates"`
	Errors     []string    `json:"errors"`
	Warnings   []string    `json:"warnings"`
}

// SameTunnel reports whether two profiles describe the same connection and forward.
func SameTunnel(a, b config.TunnelProfile) bool {
	return strings.EqualFold(a.SSHHost, b.SSHHost) && a.SSHPort == b.SSHPort && a.SSHUser == b.SSHUser &&
		a.ForwardType == b.ForwardType && a.LocalPort == b.LocalPort &&
		strings.EqualFold(a.RemoteHost, b.RemoteHost) && a.RemotePort == b.RemotePort
}

func (p *Preview) add(source string, profiles []config.TunnelProfile, warnings []string, existing []config.TunnelProfile) {
	for _, prof := range profiles {
		c := Candidate{
			Key:      fmt.Sprintf("%d", len(p.Candidates)),
			Source:   source,
			Profile:  prof,
			Warnings: warnings,
		}
		for _, e := range existing {
			if SameTunnel(e, prof) {
				c.Duplicate = true
				break
			}
		}
		for _, prev := range p.Candidates {
			if SameTunnel(prev.Profile, prof) {
				c.Duplicate = true
				break
			}
		}
		if c.Warnings == nil {
			c.Warnings = []string{}
		}
		p.Candidates = append(p.Candidates, c)
	}
}

// PreviewCommands parses pasted ssh commands into import candidates.
func PreviewCommands(text string, opts ProfileOptions, existing []config.TunnelProfile) Preview {
	pv := Preview{Source: "ssh command", Candidates: []Candidate{}, Errors: []string{}, Warnings: []string{}}
	cmds := ParseCommands(text)
	if len(cmds) == 0 {
		pv.Errors = append(pv.Errors, "no ssh command found")
	}
	for _, c := range cmds {
		if c.Err != nil {
			pv.Errors = append(pv.Errors, fmt.Sprintf("line %d: %v", c.Line, c.Err))
			continue
		}
		profiles, warnings := ToProfiles(c.Spec, opts)
		if len(profiles) == 0 {
			pv.Errors = append(pv.Errors, fmt.Sprintf("line %d: %s", c.Line, strings.Join(warnings, "; ")))
			continue
		}
		pv.add(fmt.Sprintf("line %d", c.Line), profiles, warnings, existing)
	}
	return pv
}

// PreviewConfig turns every concrete Host block of cfg into import candidates.
// Hosts without forwards are reported in Warnings and skipped.
func PreviewConfig(cfg *SSHConfig, source string, opts ProfileOptions, existing []config.TunnelProfile) Preview {
	pv := Preview{Source: source, Candidates: []Candidate{}, Errors: []string{}, Warnings: append([]string{}, cfg.Warnings...)}
	opts.Config = cfg
	var noForwards []string
	for _, alias := range cfg.Hosts() {
		spec := cfg.Resolve(alias)
		if len(spec.Forwards) == 0 {
			noForwards = append(noForwards, alias)
			continue
		}
		profiles, warnings := ToProfiles(spec, opts)
		pv.add("Host "+alias, profiles, warnings, existing)
	}
	if len(noForwards) > 0 {
		pv.Warnings = append(pv.Warnings, fmt.Sprintf("%d host(s) without forwards skipped: %s", len(noForwards), strings.Join(noForwards, ", ")))
	}
	if len(cfg.Hosts()) == 0 {
		pv.Errors = append(pv.Errors, "no concrete Host entries found (wildcard hosts are skipped)")
	}
	return pv
}
