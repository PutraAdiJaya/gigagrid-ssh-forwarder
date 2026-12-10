package sshcli

import (
	"fmt"
	"path"
	"strings"

	"sshtunnel/internal/config"
)

// Tokenize splits a command line into words using POSIX-shell-like rules:
// single quotes, double quotes and backslash escapes. To stay friendly to
// Windows paths (C:\Users\me\.ssh\id_ed25519) a backslash is only treated as
// an escape when it precedes whitespace, a quote, another backslash or '$'.
func Tokenize(line string) ([]string, error) {
	var (
		words              []string
		cur                strings.Builder
		inWord             bool
		inSingle, inDouble bool
	)
	flush := func() {
		if inWord {
			words = append(words, cur.String())
			cur.Reset()
			inWord = false
		}
	}
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case inSingle:
			if c == '\'' {
				inSingle = false
			} else {
				cur.WriteByte(c)
			}
		case inDouble:
			if c == '"' {
				inDouble = false
			} else if c == '\\' && i+1 < len(line) && strings.IndexByte("\"\\$`", line[i+1]) >= 0 {
				i++
				cur.WriteByte(line[i])
			} else {
				cur.WriteByte(c)
			}
		case c == '\'':
			inSingle, inWord = true, true
		case c == '"':
			inDouble, inWord = true, true
		case c == '\\' && i+1 < len(line) && strings.IndexByte(" \t'\"\\$", line[i+1]) >= 0:
			i++
			cur.WriteByte(line[i])
			inWord = true
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			flush()
		default:
			cur.WriteByte(c)
			inWord = true
		}
	}
	if inSingle || inDouble {
		return nil, fmt.Errorf("unterminated quote")
	}
	flush()
	return words, nil
}

const (
	flagsWithArg = "BbcDEeFIiJLlmOoPpQRSWw"
	flagsNoArg   = "46AaCfGgKkMNnqsTtVvXxYy"
)

// ParseCommand parses a single ssh (or autossh) command line.
func ParseCommand(line string) (HostSpec, error) {
	var spec HostSpec
	words, err := Tokenize(line)
	if err != nil {
		return spec, err
	}
	// Strip shell prompt and env assignments / sudo-like prefixes.
	for len(words) > 0 && (words[0] == "$" || words[0] == ">" || words[0] == "PS>" || strings.Contains(words[0], "=")) {
		words = words[1:]
	}
	if len(words) == 0 {
		return spec, fmt.Errorf("empty command")
	}
	prog := strings.ToLower(path.Base(strings.ReplaceAll(words[0], "\\", "/")))
	prog = strings.TrimSuffix(prog, ".exe")
	if prog != "ssh" && prog != "autossh" {
		return spec, fmt.Errorf("not an ssh command (starts with %q)", words[0])
	}
	argFlags := flagsWithArg
	noArgFlags := flagsNoArg
	if prog == "autossh" {
		argFlags += "M"
		noArgFlags = strings.ReplaceAll(noArgFlags, "M", "")
	}

	var destination string
	args := words[1:]
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			if destination == "" && i+1 < len(args) {
				destination = args[i+1]
				i++
			}
			if i+1 < len(args) {
				spec.warn("remote command %q ignored", strings.Join(args[i+1:], " "))
			}
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			if destination == "" {
				destination = a
				continue
			}
			spec.warn("remote command %q ignored", strings.Join(args[i:], " "))
			break
		}
		// getopt-style cluster, e.g. -NfL 8080:host:80
		for j := 1; j < len(a); j++ {
			c := a[j]
			if strings.IndexByte(argFlags, c) >= 0 {
				val := a[j+1:]
				if val == "" {
					if i+1 >= len(args) {
						return spec, fmt.Errorf("option -%c requires an argument", c)
					}
					i++
					val = args[i]
				}
				if err := spec.applyFlag(c, val); err != nil {
					spec.warn("%v", err)
				}
				break
			}
			if strings.IndexByte(noArgFlags, c) < 0 {
				spec.warn("unknown option -%c ignored", c)
			}
		}
	}
	if destination == "" {
		return spec, fmt.Errorf("no destination host found")
	}
	dest, err := parseUserHostPort(destination)
	if err != nil {
		return spec, fmt.Errorf("destination %q: %v", destination, err)
	}
	spec.Alias = dest.Host
	if dest.User != "" && spec.mark("user") {
		spec.User = dest.User
	}
	if dest.Port != 0 && spec.mark("port") {
		spec.Port = dest.Port
	}
	return spec, nil
}

func (h *HostSpec) applyFlag(c byte, val string) error {
	switch c {
	case 'L':
		f, err := ParseForward(config.ForwardLocal, val)
		if err != nil {
			return err
		}
		h.Forwards = append(h.Forwards, f)
	case 'R':
		f, err := ParseForward(config.ForwardRemote, val)
		if err != nil {
			return err
		}
		h.Forwards = append(h.Forwards, f)
	case 'D':
		f, err := ParseForward(config.ForwardDynamic, val)
		if err != nil {
			return err
		}
		h.Forwards = append(h.Forwards, f)
	case 'p':
		_, err := h.applyOption("port", []string{val})
		return err
	case 'i':
		_, err := h.applyOption("identityfile", []string{val})
		return err
	case 'J':
		_, err := h.applyOption("proxyjump", []string{val})
		return err
	case 'l':
		_, err := h.applyOption("user", []string{val})
		return err
	case 'o':
		key, value := splitKeyValue(val)
		var args []string
		switch strings.ToLower(key) {
		case "localforward", "remoteforward", "dynamicforward":
			args = strings.Fields(value)
		default:
			if value != "" {
				args = []string{value}
			}
		}
		ok, err := h.applyOption(key, args)
		if err != nil {
			return fmt.Errorf("-o %s", err)
		}
		_ = ok // other options (StrictHostKeyChecking, ExitOnForwardFailure, ...) are ignored
	case 'F':
		h.warn("-F %s ignored (use \"Import from SSH config\" to read a config file)", val)
	}
	return nil
}

// splitKeyValue splits "Key=Value", "Key Value" or "Key = Value".
func splitKeyValue(s string) (string, string) {
	s = strings.TrimSpace(s)
	idx := strings.IndexAny(s, "= \t")
	if idx < 0 {
		return s, ""
	}
	key := s[:idx]
	rest := strings.TrimSpace(s[idx:])
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "="))
	return key, rest
}

// ParsedCommand is one logical command from a multi-line paste.
type ParsedCommand struct {
	Line int // 1-based line where the command starts
	Text string
	Spec HostSpec
	Err  error
}

// ParseCommands parses pasted text that may contain several ssh commands, one
// per line. Line continuations (trailing \, ^ or `) are joined; blank lines and
// lines starting with # or // are skipped. Commands joined with && or ; are split.
func ParseCommands(text string) []ParsedCommand {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	var out []ParsedCommand
	var buf strings.Builder
	start := 0
	for i, raw := range lines {
		line := strings.TrimRight(raw, " \t")
		if buf.Len() == 0 {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
				continue
			}
			start = i + 1
		}
		cont := false
		for _, suf := range []string{"\\", "^", "`"} {
			if strings.HasSuffix(line, suf) && !strings.HasSuffix(line, "\\\\") {
				line = strings.TrimSuffix(line, suf)
				cont = true
				break
			}
		}
		buf.WriteString(line)
		buf.WriteByte(' ')
		if cont && i < len(lines)-1 {
			continue
		}
		for _, cmd := range splitChain(buf.String()) {
			if strings.TrimSpace(cmd) == "" {
				continue
			}
			spec, err := ParseCommand(cmd)
			out = append(out, ParsedCommand{Line: start, Text: strings.TrimSpace(cmd), Spec: spec, Err: err})
		}
		buf.Reset()
	}
	return out
}

// splitChain splits on unquoted ";", "&&" and "||".
func splitChain(s string) []string {
	var parts []string
	var cur strings.Builder
	inS, inD := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'' && !inD:
			inS = !inS
		case c == '"' && !inS:
			inD = !inD
		case !inS && !inD && c == ';':
			parts = append(parts, cur.String())
			cur.Reset()
			continue
		case !inS && !inD && (c == '&' || c == '|') && i+1 < len(s) && s[i+1] == c:
			parts = append(parts, cur.String())
			cur.Reset()
			i++
			continue
		}
		cur.WriteByte(c)
	}
	return append(parts, cur.String())
}
