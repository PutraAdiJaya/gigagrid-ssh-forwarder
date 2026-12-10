// Package sshcli converts between OpenSSH command lines / ssh_config files and
// the app's tunnel profiles.
package sshcli

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"sshtunnel/internal/config"
)

// Forward is a single port forward (-L, -R or -D).
//
// For local and dynamic forwards Bind* is the local listening address and
// Dest* is the destination reached through the SSH server.
// For remote forwards Bind* is the listening address on the SSH server and
// Dest* is the address dialled from this machine.
type Forward struct {
	Type     config.ForwardType `json:"type"`
	BindHost string             `json:"bindHost"`
	BindPort int                `json:"bindPort"`
	DestHost string             `json:"destHost,omitempty"`
	DestPort int                `json:"destPort,omitempty"`
}

// HostSpec is the connection information gathered from a command line or a
// resolved Host block. Scalar values follow OpenSSH "first obtained value
// wins" semantics.
type HostSpec struct {
	Alias               string
	HostName            string
	User                string
	Port                int
	IdentityFile        string
	ProxyJump           string
	ServerAliveInterval int
	Forwards            []Forward
	Warnings            []string

	set map[string]bool
}

func (h *HostSpec) isSet(key string) bool { return h.set != nil && h.set[key] }

func (h *HostSpec) mark(key string) bool {
	if h.set == nil {
		h.set = map[string]bool{}
	}
	if h.set[key] {
		return false
	}
	h.set[key] = true
	return true
}

func (h *HostSpec) warn(format string, args ...interface{}) {
	h.Warnings = append(h.Warnings, fmt.Sprintf(format, args...))
}

// mergeConnection fills unset connection settings from other (forwards are not merged).
func (h *HostSpec) mergeConnection(other HostSpec) {
	if other.isSet("hostname") && h.mark("hostname") {
		h.HostName = other.HostName
	}
	if other.isSet("user") && h.mark("user") {
		h.User = other.User
	}
	if other.isSet("port") && h.mark("port") {
		h.Port = other.Port
	}
	if other.isSet("identityfile") && h.mark("identityfile") {
		h.IdentityFile = other.IdentityFile
	}
	if other.isSet("proxyjump") && h.mark("proxyjump") {
		h.ProxyJump = other.ProxyJump
	}
	if other.isSet("serveraliveinterval") && h.mark("serveraliveinterval") {
		h.ServerAliveInterval = other.ServerAliveInterval
	}
}

// applyOption applies an ssh_config style keyword (from a config file or -o).
// It returns false when the keyword is not one we handle.
func (h *HostSpec) applyOption(key string, args []string) (bool, error) {
	key = strings.ToLower(key)
	if len(args) == 0 {
		return true, fmt.Errorf("%s: missing value", key)
	}
	value := strings.Join(args, " ")
	switch key {
	case "hostname":
		if h.mark("hostname") {
			h.HostName = value
		}
	case "user":
		if h.mark("user") {
			h.User = value
		}
	case "port":
		p, err := parsePort(value)
		if err != nil {
			return true, fmt.Errorf("Port: %v", err)
		}
		if h.mark("port") {
			h.Port = p
		}
	case "identityfile":
		if h.mark("identityfile") {
			if strings.EqualFold(value, "none") {
				value = ""
			}
			h.IdentityFile = value
		}
	case "proxyjump":
		if h.mark("proxyjump") {
			if strings.EqualFold(value, "none") {
				value = ""
			}
			h.ProxyJump = value
		}
	case "serveraliveinterval":
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 {
			return true, fmt.Errorf("ServerAliveInterval: invalid value %q", value)
		}
		if h.mark("serveraliveinterval") {
			h.ServerAliveInterval = n
		}
	case "localforward", "remoteforward":
		t := config.ForwardLocal
		if key == "remoteforward" {
			t = config.ForwardRemote
		}
		if len(args) == 1 && t == config.ForwardRemote {
			return true, fmt.Errorf("RemoteForward %s: remote dynamic (SOCKS) forwarding is not supported", value)
		}
		if len(args) != 2 {
			return true, fmt.Errorf("%s: expected \"[bind:]port host:hostport\", got %q", key, value)
		}
		f, err := ParseForward(t, args[0]+":"+args[1])
		if err != nil {
			return true, err
		}
		h.Forwards = append(h.Forwards, f)
	case "dynamicforward":
		f, err := ParseForward(config.ForwardDynamic, args[0])
		if err != nil {
			return true, err
		}
		h.Forwards = append(h.Forwards, f)
	case "proxycommand":
		if !strings.EqualFold(value, "none") {
			h.warn("ProxyCommand is not supported and was ignored")
		}
	default:
		return false, nil
	}
	return true, nil
}

func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("invalid port %q", s)
	}
	return p, nil
}

// splitFields splits a forward spec on ':' honouring [IPv6] brackets. The
// alternative OpenSSH syntax using '/' as separator is also accepted.
func splitFields(s string) ([]string, error) {
	sep := byte(':')
	if !strings.Contains(s, ":") && strings.Contains(s, "/") {
		sep = '/'
	}
	var fields []string
	var cur strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '[':
			end := strings.IndexByte(s[i:], ']')
			if end < 0 {
				return nil, fmt.Errorf("unbalanced '[' in %q", s)
			}
			cur.WriteString(s[i+1 : i+end])
			i += end
		case c == sep:
			fields = append(fields, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	fields = append(fields, cur.String())
	return fields, nil
}

func normalizeBind(host string, given bool) string {
	if !given {
		return "127.0.0.1"
	}
	if host == "" || host == "*" {
		return "0.0.0.0"
	}
	return host
}

// ParseForward parses -L/-R ([bind:]port:host:hostport) or -D ([bind:]port).
func ParseForward(t config.ForwardType, spec string) (Forward, error) {
	flag := map[config.ForwardType]string{config.ForwardLocal: "-L", config.ForwardRemote: "-R", config.ForwardDynamic: "-D"}[t]
	if strings.HasPrefix(spec, "/") || strings.Contains(spec, ":/") {
		return Forward{}, fmt.Errorf("%s %s: Unix domain socket forwarding is not supported", flag, spec)
	}
	fields, err := splitFields(spec)
	if err != nil {
		return Forward{}, fmt.Errorf("%s %s: %v", flag, spec, err)
	}
	f := Forward{Type: t}
	switch t {
	case config.ForwardDynamic:
		switch len(fields) {
		case 1:
			f.BindHost = normalizeBind("", false)
			f.BindPort, err = parsePort(fields[0])
		case 2:
			f.BindHost = normalizeBind(fields[0], true)
			f.BindPort, err = parsePort(fields[1])
		default:
			err = fmt.Errorf("expected [bind_address:]port")
		}
	default:
		var bind, port, host, hostport string
		given := false
		switch len(fields) {
		case 3:
			port, host, hostport = fields[0], fields[1], fields[2]
		case 4:
			bind, port, host, hostport = fields[0], fields[1], fields[2], fields[3]
			given = true
		case 1, 2:
			if t == config.ForwardRemote {
				return Forward{}, fmt.Errorf("-R %s: remote dynamic (SOCKS) forwarding is not supported", spec)
			}
			fallthrough
		default:
			return Forward{}, fmt.Errorf("%s %s: expected [bind_address:]port:host:hostport", flag, spec)
		}
		f.BindHost = normalizeBind(bind, given)
		if f.BindPort, err = parsePort(port); err == nil {
			f.DestHost = host
			if host == "" {
				err = fmt.Errorf("missing destination host")
			} else {
				f.DestPort, err = parsePort(hostport)
			}
		}
	}
	if err != nil {
		return Forward{}, fmt.Errorf("%s %s: %v", flag, spec, err)
	}
	return f, nil
}

// Jump is one parsed ProxyJump hop.
type Jump struct {
	User string
	Host string
	Port int // 0 = not specified
}

// ParseJump parses a ProxyJump value ("[user@]host[:port][,next...]") and
// returns its hops.
func ParseJump(s string) ([]Jump, error) {
	var hops []Jump
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		j, err := parseUserHostPort(part)
		if err != nil {
			return nil, fmt.Errorf("ProxyJump %q: %v", s, err)
		}
		hops = append(hops, j)
	}
	return hops, nil
}

// parseUserHostPort parses "[ssh://][user@]host[:port]" (IPv6 in brackets).
func parseUserHostPort(s string) (Jump, error) {
	var j Jump
	s = strings.TrimPrefix(s, "ssh://")
	s = strings.TrimSuffix(s, "/")
	if at := strings.LastIndex(s, "@"); at >= 0 {
		j.User = s[:at]
		s = s[at+1:]
	}
	if s == "" {
		return j, fmt.Errorf("missing host")
	}
	if strings.HasPrefix(s, "[") {
		end := strings.Index(s, "]")
		if end < 0 {
			return j, fmt.Errorf("unbalanced '['")
		}
		j.Host = s[1:end]
		rest := s[end+1:]
		if strings.HasPrefix(rest, ":") {
			p, err := parsePort(rest[1:])
			if err != nil {
				return j, err
			}
			j.Port = p
		}
		return j, nil
	}
	if strings.Count(s, ":") == 1 {
		host, port, _ := strings.Cut(s, ":")
		p, err := parsePort(port)
		if err != nil {
			return j, err
		}
		j.Host, j.Port = host, p
		return j, nil
	}
	j.Host = s // hostname or bare IPv6
	return j, nil
}

func formatHostPort(host string, port int) string {
	if strings.Contains(host, ":") {
		return "[" + host + "]:" + strconv.Itoa(port)
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}
