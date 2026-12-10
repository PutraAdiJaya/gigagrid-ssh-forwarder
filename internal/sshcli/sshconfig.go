package sshcli

import (
	"bufio"
	"fmt"
	"io"
	"path"
	"strings"
)

type configOption struct {
	Key  string
	Args []string
	Line int
}

// ConfigBlock is one Host (or Match) section of an ssh_config file. Options
// before the first Host line are stored in a block with pattern "*".
type ConfigBlock struct {
	Patterns []string
	Match    bool
	Line     int
	options  []configOption
}

// SSHConfig is a parsed OpenSSH client configuration file.
type SSHConfig struct {
	Blocks   []ConfigBlock
	Warnings []string
}

// ParseConfig parses an OpenSSH client config.
func ParseConfig(r io.Reader) (*SSHConfig, error) {
	cfg := &SSHConfig{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	lineNo := 0
	cur := &ConfigBlock{Patterns: []string{"*"}}
	warnedMatch, warnedInclude := false, false
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, rest := splitKeyValue(line)
		args, err := Tokenize(rest)
		if err != nil {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("line %d: %v", lineNo, err))
			continue
		}
		// Strip trailing comments.
		for i, a := range args {
			if strings.HasPrefix(a, "#") {
				args = args[:i]
				break
			}
		}
		switch strings.ToLower(key) {
		case "host":
			cfg.Blocks = append(cfg.Blocks, *cur)
			cur = &ConfigBlock{Patterns: args, Line: lineNo}
		case "match":
			cfg.Blocks = append(cfg.Blocks, *cur)
			cur = &ConfigBlock{Match: true, Line: lineNo}
			if !warnedMatch {
				cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("line %d: Match blocks are not supported and were skipped", lineNo))
				warnedMatch = true
			}
		case "include":
			if !warnedInclude {
				cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("line %d: Include is not supported; import the included file separately", lineNo))
				warnedInclude = true
			}
		default:
			cur.options = append(cur.options, configOption{Key: key, Args: args, Line: lineNo})
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	cfg.Blocks = append(cfg.Blocks, *cur)
	return cfg, nil
}

func isWildcard(p string) bool {
	return strings.ContainsAny(p, "*?") || strings.HasPrefix(p, "!")
}

// Hosts returns the concrete (non-wildcard) host aliases in file order.
func (c *SSHConfig) Hosts() []string {
	seen := map[string]bool{}
	var hosts []string
	for _, b := range c.Blocks {
		if b.Match {
			continue
		}
		for _, p := range b.Patterns {
			if isWildcard(p) || seen[p] {
				continue
			}
			seen[p] = true
			hosts = append(hosts, p)
		}
	}
	return hosts
}

// HasHost reports whether alias is declared explicitly in a Host line.
func (c *SSHConfig) HasHost(alias string) bool {
	for _, h := range c.Hosts() {
		if h == alias {
			return true
		}
	}
	return false
}

func blockMatches(b ConfigBlock, host string) bool {
	if b.Match {
		return false
	}
	matched := false
	for _, p := range b.Patterns {
		neg := strings.HasPrefix(p, "!")
		p = strings.TrimPrefix(p, "!")
		ok, err := path.Match(strings.ToLower(p), strings.ToLower(host))
		if err != nil || !ok {
			continue
		}
		if neg {
			return false
		}
		matched = true
	}
	return matched
}

// Resolve computes the effective settings for alias the way ssh does: every
// matching block is applied in file order and the first value obtained for a
// keyword wins; forwards accumulate.
func (c *SSHConfig) Resolve(alias string) HostSpec {
	spec := HostSpec{Alias: alias}
	for _, b := range c.Blocks {
		if !blockMatches(b, alias) {
			continue
		}
		for _, o := range b.options {
			if _, err := spec.applyOption(o.Key, o.Args); err != nil {
				spec.warn("line %d: %v", o.Line, err)
			}
		}
	}
	if spec.isSet("hostname") {
		spec.HostName = strings.ReplaceAll(spec.HostName, "%h", alias)
	}
	return spec
}

// ExistingAliases returns the set of Host patterns found in cfg (nil-safe).
func (c *SSHConfig) ExistingAliases() map[string]bool {
	out := map[string]bool{}
	if c == nil {
		return out
	}
	for _, b := range c.Blocks {
		for _, p := range b.Patterns {
			out[p] = true
		}
	}
	return out
}
