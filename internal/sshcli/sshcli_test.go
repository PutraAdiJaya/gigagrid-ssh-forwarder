package sshcli

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"sshtunnel/internal/config"
)

var testOpts = ProfileOptions{DefaultUser: "localuser", HomeDir: "/home/me"}

func mustParse(t *testing.T, line string) HostSpec {
	t.Helper()
	spec, err := ParseCommand(line)
	if err != nil {
		t.Fatalf("ParseCommand(%q): %v", line, err)
	}
	return spec
}

func TestTokenize(t *testing.T) {
	cases := map[string][]string{
		`ssh -i "C:\Users\Me\.ssh\id rsa" host`: {"ssh", "-i", `C:\Users\Me\.ssh\id rsa`, "host"},
		`ssh -i C:\Users\Me\.ssh\id_rsa host`:   {"ssh", "-i", `C:\Users\Me\.ssh\id_rsa`, "host"},
		`ssh -i '/tmp/my key' host`:             {"ssh", "-i", "/tmp/my key", "host"},
		`ssh -i /tmp/my\ key host`:              {"ssh", "-i", "/tmp/my key", "host"},
		`ssh -o 'User=o'\''brien' host`:         {"ssh", "-o", "User=o'brien", "host"},
		"ssh\t-N   host":                        {"ssh", "-N", "host"},
	}
	for in, want := range cases {
		got, err := Tokenize(in)
		if err != nil {
			t.Fatalf("Tokenize(%q): %v", in, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Tokenize(%q) = %q, want %q", in, got, want)
		}
	}
	if _, err := Tokenize(`ssh "unterminated`); err == nil {
		t.Error("expected error for unterminated quote")
	}
}

func TestParseForward(t *testing.T) {
	cases := []struct {
		t    config.ForwardType
		in   string
		want Forward
	}{
		{config.ForwardLocal, "15432:db.internal:5432", Forward{config.ForwardLocal, "127.0.0.1", 15432, "db.internal", 5432}},
		{config.ForwardLocal, "0.0.0.0:8080:web:80", Forward{config.ForwardLocal, "0.0.0.0", 8080, "web", 80}},
		{config.ForwardLocal, "*:8080:web:80", Forward{config.ForwardLocal, "0.0.0.0", 8080, "web", 80}},
		{config.ForwardLocal, ":8080:web:80", Forward{config.ForwardLocal, "0.0.0.0", 8080, "web", 80}},
		{config.ForwardLocal, "[::1]:8080:[fe80::1]:80", Forward{config.ForwardLocal, "::1", 8080, "fe80::1", 80}},
		{config.ForwardLocal, "8080/web/80", Forward{config.ForwardLocal, "127.0.0.1", 8080, "web", 80}},
		{config.ForwardRemote, "9000:localhost:3000", Forward{config.ForwardRemote, "127.0.0.1", 9000, "localhost", 3000}},
		{config.ForwardRemote, "0.0.0.0:9000:localhost:3000", Forward{config.ForwardRemote, "0.0.0.0", 9000, "localhost", 3000}},
		{config.ForwardDynamic, "1080", Forward{config.ForwardDynamic, "127.0.0.1", 1080, "", 0}},
		{config.ForwardDynamic, "0.0.0.0:1080", Forward{config.ForwardDynamic, "0.0.0.0", 1080, "", 0}},
	}
	for _, c := range cases {
		got, err := ParseForward(c.t, c.in)
		if err != nil {
			t.Fatalf("ParseForward(%s, %q): %v", c.t, c.in, err)
		}
		if got != c.want {
			t.Errorf("ParseForward(%s, %q) = %+v, want %+v", c.t, c.in, got, c.want)
		}
	}
	bad := []struct {
		t  config.ForwardType
		in string
	}{
		{config.ForwardLocal, "8080"},
		{config.ForwardLocal, "99999:db:5432"},
		{config.ForwardLocal, "8080:db:abc"},
		{config.ForwardLocal, "/tmp/sock:/var/run/sock"},
		{config.ForwardRemote, "9000"},
		{config.ForwardDynamic, "a:b:c"},
	}
	for _, c := range bad {
		if _, err := ParseForward(c.t, c.in); err == nil {
			t.Errorf("ParseForward(%s, %q): expected error", c.t, c.in)
		}
	}
}

func TestParseCommandFull(t *testing.T) {
	spec := mustParse(t, `ssh -N -L 15432:db.internal:5432 -L 6379:redis:6379 -p 2222 -i ~/.ssh/id_ed25519 -J jump@bastion user@host`)
	if spec.Alias != "host" || spec.User != "user" || spec.Port != 2222 || spec.IdentityFile != "~/.ssh/id_ed25519" || spec.ProxyJump != "jump@bastion" {
		t.Fatalf("unexpected spec: %+v", spec)
	}
	profiles, warnings := ToProfiles(spec, testOpts)
	if len(warnings) != 0 {
		t.Errorf("unexpected warnings: %v", warnings)
	}
	if len(profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(profiles))
	}
	p := profiles[0]
	if p.SSHHost != "host" || p.SSHPort != 2222 || p.SSHUser != "user" || p.AuthType != config.AuthKey ||
		p.KeyFile != filepath.Join("/home/me", ".ssh", "id_ed25519") || p.JumpHost != "bastion" || p.JumpUser != "jump" || p.JumpPort != 22 ||
		p.ForwardType != config.ForwardLocal || p.LocalHost != "127.0.0.1" || p.LocalPort != 15432 || p.RemoteHost != "db.internal" || p.RemotePort != 5432 {
		t.Errorf("profile 0 wrong: %+v", p)
	}
	if !strings.Contains(p.Name, "PostgreSQL") {
		t.Errorf("expected preset name in %q", p.Name)
	}
	if profiles[1].LocalPort != 6379 || profiles[1].RemoteHost != "redis" || profiles[1].SSHHost != "host" {
		t.Errorf("profile 1 wrong: %+v", profiles[1])
	}
}

func TestParseCommandVariants(t *testing.T) {
	// Clustered flags, attached values, -l, -o forms, ignored flags, remote command.
	spec := mustParse(t, `ssh -fNTCq -vvv -L5432:db:5432 -D 0.0.0.0:1080 -R 9000:localhost:3000 -l admin -oPort=2200 -o "ServerAliveInterval 30" -o IdentityFile=/k/id -o ProxyJump=j1:2201 -o StrictHostKeyChecking=no example.com uptime`)
	if spec.User != "admin" || spec.Port != 2200 || spec.ServerAliveInterval != 30 || spec.IdentityFile != "/k/id" || spec.ProxyJump != "j1:2201" || spec.Alias != "example.com" {
		t.Fatalf("unexpected: %+v", spec)
	}
	if len(spec.Forwards) != 3 {
		t.Fatalf("expected 3 forwards, got %+v", spec.Forwards)
	}
	if len(spec.Warnings) != 1 || !strings.Contains(spec.Warnings[0], "uptime") {
		t.Errorf("expected remote command warning, got %v", spec.Warnings)
	}
	profiles, _ := ToProfiles(spec, testOpts)
	if profiles[0].KeepaliveInterval != 30 || profiles[0].JumpPort != 2201 || profiles[0].JumpHost != "j1" || profiles[0].JumpUser != "" {
		t.Errorf("unexpected profile: %+v", profiles[0])
	}
	if profiles[1].ForwardType != config.ForwardDynamic || profiles[1].LocalHost != "0.0.0.0" || profiles[1].LocalPort != 1080 {
		t.Errorf("dynamic wrong: %+v", profiles[1])
	}
	r := profiles[2]
	if r.ForwardType != config.ForwardRemote || r.RemoteHost != "127.0.0.1" || r.RemotePort != 9000 || r.LocalHost != "localhost" || r.LocalPort != 3000 {
		t.Errorf("remote wrong: %+v", r)
	}

	// -p wins over port in ssh:// URI; options after destination; first -p wins.
	spec = mustParse(t, `ssh ssh://bob@h:2000 -p 3000 -p 4000 -L 1:a:2`)
	if spec.Port != 3000 || spec.User != "bob" || spec.Alias != "h" || len(spec.Forwards) != 1 {
		t.Errorf("unexpected: %+v", spec)
	}

	// Default user, agent auth, no forwards → warning, no profiles.
	spec = mustParse(t, `ssh.exe host`)
	profiles, warnings := ToProfiles(spec, testOpts)
	if len(profiles) != 0 || len(warnings) != 2 {
		t.Errorf("expected no profiles and 2 warnings, got %v %v", profiles, warnings)
	}
	spec = mustParse(t, `$ /usr/bin/ssh -L 8080:web:80 host`)
	profiles, _ = ToProfiles(spec, testOpts)
	if profiles[0].SSHUser != "localuser" || profiles[0].AuthType != config.AuthAgent {
		t.Errorf("defaults wrong: %+v", profiles[0])
	}

	for _, bad := range []string{"", "scp file host:", "ssh -L 1:a:2", "ssh -p"} {
		if _, err := ParseCommand(bad); err == nil {
			t.Errorf("ParseCommand(%q): expected error", bad)
		}
	}
}

func TestParseCommandsMultiLine(t *testing.T) {
	text := "# my tunnels\n" +
		"ssh -N -L 5432:db:5432 \\\n   -L 6379:redis:6379 u@a\n" +
		"\n" +
		"ssh -N -D 1080 u@b ^\n" +
		"ssh -L 1:x:2 u@c; ssh -L 3:y:4 u@d\n" +
		"not a command\n"
	cmds := ParseCommands(text)
	// Line 4 ends with ^ so it continues onto line 5: "ssh -N -D 1080 u@b ssh -L ..." → remote command warning.
	if len(cmds) != 4 {
		for _, c := range cmds {
			t.Logf("%d %q %v", c.Line, c.Text, c.Err)
		}
		t.Fatalf("expected 4 commands, got %d", len(cmds))
	}
	if cmds[0].Line != 2 || len(cmds[0].Spec.Forwards) != 2 {
		t.Errorf("first command wrong: %+v", cmds[0])
	}
	if cmds[1].Line != 5 || cmds[1].Spec.Alias != "b" {
		t.Errorf("second command wrong: %+v", cmds[1])
	}
	if cmds[2].Spec.Alias != "d" || cmds[3].Err == nil {
		t.Errorf("expected error for non-ssh line")
	}

	pv := PreviewCommands("ssh -L 1:x:2 u@c && ssh -L 3:y:4 u@d\nssh -L 1:x:2 u@c", testOpts, nil)
	if len(pv.Candidates) != 3 || len(pv.Errors) != 0 {
		t.Fatalf("unexpected preview: %+v", pv)
	}
	if pv.Candidates[0].Duplicate || pv.Candidates[1].Duplicate || !pv.Candidates[2].Duplicate {
		t.Errorf("duplicate detection wrong: %+v", pv.Candidates)
	}
}

const sampleConfig = `
# global
ServerAliveInterval 45

Host bastion
    HostName bastion.example.com
    User jump
    Port 2222

Host prod-db db-alias
    HostName 10.0.0.5
    User deploy
    IdentityFile ~/.ssh/prod_ed25519
    ProxyJump bastion
    LocalForward 15432 localhost:5432
    LocalForward 127.0.0.1:16379 redis.internal:6379

Host socks
    HostName=proxy.example.com
    DynamicForward 1080
    RemoteForward 0.0.0.0:9000 localhost:3000
    ServerAliveInterval 10

Host *.internal
    User internal-user

Host app.internal
    LocalForward 8080 localhost:80   # trailing comment

Host *
    User fallback
    IdentityFile ~/.ssh/id_rsa

Match host foo
    LocalForward 1 a:2

Include ~/.ssh/config.d/*
`

func parseSample(t *testing.T) *SSHConfig {
	t.Helper()
	cfg, err := ParseConfig(strings.NewReader(sampleConfig))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestParseConfig(t *testing.T) {
	cfg := parseSample(t)
	if got := cfg.Hosts(); !reflect.DeepEqual(got, []string{"bastion", "prod-db", "db-alias", "socks", "app.internal"}) {
		t.Fatalf("Hosts() = %v", got)
	}
	if len(cfg.Warnings) != 2 {
		t.Errorf("expected Match+Include warnings, got %v", cfg.Warnings)
	}
	r := cfg.Resolve("prod-db")
	if r.HostName != "10.0.0.5" || r.User != "deploy" || r.ServerAliveInterval != 45 || r.IdentityFile != "~/.ssh/prod_ed25519" || len(r.Forwards) != 2 {
		t.Errorf("resolve prod-db: %+v", r)
	}
	r = cfg.Resolve("app.internal")
	if r.User != "internal-user" || r.IdentityFile != "~/.ssh/id_rsa" || len(r.Forwards) != 1 || r.Forwards[0].BindPort != 8080 {
		t.Errorf("resolve app.internal: %+v", r)
	}

	pv := PreviewConfig(cfg, "test", testOpts, nil)
	// prod-db: 2, db-alias: 2 (dupes), socks: 2, app.internal: 1. bastion has none.
	if len(pv.Candidates) != 7 {
		for _, c := range pv.Candidates {
			t.Logf("%s %+v", c.Source, c.Profile)
		}
		t.Fatalf("expected 7 candidates, got %d", len(pv.Candidates))
	}
	db := pv.Candidates[0].Profile
	if db.SSHHost != "10.0.0.5" || db.JumpHost != "bastion.example.com" || db.JumpUser != "jump" || db.JumpPort != 2222 ||
		db.KeyFile != filepath.Join("/home/me", ".ssh", "prod_ed25519") || db.KeepaliveInterval != 45 || db.LocalPort != 15432 || db.RemoteHost != "localhost" {
		t.Errorf("prod-db profile wrong: %+v", db)
	}
	if !pv.Candidates[2].Duplicate || !pv.Candidates[3].Duplicate {
		t.Errorf("db-alias candidates should be duplicates")
	}
	socks := pv.Candidates[4].Profile
	if socks.SSHHost != "proxy.example.com" || socks.ForwardType != config.ForwardDynamic || socks.KeepaliveInterval != 45 /* global value comes first and wins */ || socks.SSHUser != "fallback" {
		t.Errorf("socks profile wrong: %+v", socks)
	}
	if len(pv.Warnings) != 3 || !strings.Contains(pv.Warnings[2], "bastion") {
		t.Errorf("warnings: %v", pv.Warnings)
	}
}

func TestCommandUsesConfigAlias(t *testing.T) {
	cfg := parseSample(t)
	opts := testOpts
	opts.Config = cfg
	spec := mustParse(t, "ssh -N -L 5433:db:5432 -l override prod-db")
	profiles, _ := ToProfiles(spec, opts)
	if len(profiles) != 1 {
		t.Fatalf("got %d profiles", len(profiles))
	}
	p := profiles[0]
	if p.SSHHost != "10.0.0.5" || p.SSHUser != "override" || p.JumpHost != "bastion.example.com" || p.AuthType != config.AuthKey {
		t.Errorf("unexpected: %+v", p)
	}
}

func sampleProfiles() []config.TunnelProfile {
	return []config.TunnelProfile{
		{Name: "Postgres prod", SSHHost: "db.example.com", SSHPort: 2222, SSHUser: "deploy", AuthType: config.AuthKey, KeyFile: "/home/me/.ssh/id_ed25519",
			JumpHost: "bastion.example.com", JumpUser: "jump", JumpPort: 2200, ForwardType: config.ForwardLocal, LocalHost: "127.0.0.1", LocalPort: 15432, RemoteHost: "localhost", RemotePort: 5432, AutoReconn: true, KeepaliveInterval: 30},
		{Name: "Redis prod", SSHHost: "db.example.com", SSHPort: 2222, SSHUser: "deploy", AuthType: config.AuthKey, KeyFile: "/home/me/.ssh/id_ed25519",
			JumpHost: "bastion.example.com", JumpUser: "jump", JumpPort: 2200, ForwardType: config.ForwardLocal, LocalHost: "0.0.0.0", LocalPort: 16379, RemoteHost: "redis.internal", RemotePort: 6379, AutoReconn: true, KeepaliveInterval: 30},
		{Name: "SOCKS", SSHHost: "proxy.example.com", SSHPort: 22, SSHUser: "me", AuthType: config.AuthAgent, ForwardType: config.ForwardDynamic, LocalHost: "127.0.0.1", LocalPort: 1080, AutoReconn: true},
		{Name: "Expose dev server", SSHHost: "proxy.example.com", SSHPort: 22, SSHUser: "me", AuthType: config.AuthAgent, ForwardType: config.ForwardRemote, LocalHost: "localhost", LocalPort: 3000, RemoteHost: "0.0.0.0", RemotePort: 9000, AutoReconn: true},
		{Name: "IPv6 & spaces", SSHHost: "fd00::10", SSHPort: 22, SSHUser: "admin", AuthType: config.AuthKey, KeyFile: "/home/me/my keys/id_rsa", ForwardType: config.ForwardLocal, LocalHost: "::1", LocalPort: 8443, RemoteHost: "fd00::20", RemotePort: 443, AutoReconn: true},
		{Name: "Password host", SSHHost: "legacy.example.com", SSHPort: 22, SSHUser: "root", AuthType: config.AuthPassword, ForwardType: config.ForwardLocal, LocalHost: "127.0.0.1", LocalPort: 13306, RemoteHost: "127.0.0.1", RemotePort: 3306, AutoReconn: true},
	}
}

// connection/forward fields that must survive a round trip.
func essential(p config.TunnelProfile) config.TunnelProfile {
	if p.AuthType == config.AuthPassword {
		p.AuthType = config.AuthAgent // ssh CLI has no notion of a stored password
	}
	return config.TunnelProfile{
		SSHHost: p.SSHHost, SSHPort: p.SSHPort, SSHUser: p.SSHUser, AuthType: p.AuthType, KeyFile: p.KeyFile,
		JumpHost: p.JumpHost, JumpUser: p.JumpUser, JumpPort: p.JumpPort, ForwardType: p.ForwardType,
		LocalHost: p.LocalHost, LocalPort: p.LocalPort, RemoteHost: p.RemoteHost, RemotePort: p.RemotePort,
		KeepaliveInterval: p.KeepaliveInterval, AutoReconn: true,
	}
}

func compareRoundTrip(t *testing.T, in, out []config.TunnelProfile) {
	t.Helper()
	if len(in) != len(out) {
		t.Fatalf("round trip: %d profiles in, %d out", len(in), len(out))
	}
	for i := range in {
		if a, b := essential(in[i]), essential(out[i]); !reflect.DeepEqual(a, b) {
			t.Errorf("round trip mismatch #%d:\n in:  %+v\n out: %+v", i, a, b)
		}
	}
}

func TestGenerateCommands(t *testing.T) {
	cmds := GenerateCommands(sampleProfiles(), StylePOSIX)
	if len(cmds) != 4 {
		t.Fatalf("expected 4 commands (grouped), got %d", len(cmds))
	}
	want := "ssh -N -p 2222 -i /home/me/.ssh/id_ed25519 -J jump@bastion.example.com:2200 -o ServerAliveInterval=30 -L 15432:localhost:5432 -L 0.0.0.0:16379:redis.internal:6379 deploy@db.example.com"
	if cmds[0].Command != want {
		t.Errorf("command 0:\n got  %s\n want %s", cmds[0].Command, want)
	}
	if cmds[1].Command != "ssh -N -D 1080 -R 0.0.0.0:9000:localhost:3000 me@proxy.example.com" {
		t.Errorf("command 1: %s", cmds[1].Command)
	}
	if cmds[2].Command != "ssh -N -i '/home/me/my keys/id_rsa' -L '[::1]:8443:[fd00::20]:443' admin@fd00::10" {
		t.Errorf("command 2: %s", cmds[2].Command)
	}
	if len(cmds[3].Notes) != 1 || strings.Contains(cmds[3].Command, "assword") {
		t.Errorf("password note missing or leaked: %+v", cmds[3])
	}
	win := GenerateCommands(sampleProfiles()[4:5], StyleWindows)
	if win[0].Command != `ssh -N -i "/home/me/my keys/id_rsa" -L "[::1]:8443:[fd00::20]:443" admin@fd00::10` {
		t.Errorf("windows style: %s", win[0].Command)
	}
	text := FormatCommands(cmds, true)
	if !strings.Contains(text, "# Postgres prod, Redis prod\n") {
		t.Errorf("comments missing:\n%s", text)
	}
}

func TestCommandRoundTrip(t *testing.T) {
	in := sampleProfiles()
	for _, style := range []string{StylePOSIX, StyleWindows} {
		text := FormatCommands(GenerateCommands(in, style), true)
		pv := PreviewCommands(text, ProfileOptions{DefaultUser: "x", HomeDir: "/home/me"}, nil)
		if len(pv.Errors) != 0 {
			t.Fatalf("%s: errors %v\n%s", style, pv.Errors, text)
		}
		var out []config.TunnelProfile
		for _, c := range pv.Candidates {
			out = append(out, c.Profile)
		}
		compareRoundTrip(t, in, out)
	}
}

func TestConfigRoundTrip(t *testing.T) {
	in := sampleProfiles()
	hosts := GenerateConfig(in, map[string]bool{"db.example.com": true})
	if len(hosts) != 4 {
		t.Fatalf("expected 4 hosts, got %d", len(hosts))
	}
	if hosts[0].Alias != "db.example.com-2" || hosts[2].Alias != "ipv6-spaces" {
		t.Errorf("aliases: %s %s", hosts[0].Alias, hosts[2].Alias)
	}
	text := FormatConfig(hosts)
	if regexp.MustCompile(`(?im)^\s+(password|passphrase)\b`).MatchString(text) {
		t.Errorf("secret-looking content in export:\n%s", text)
	}
	if !strings.Contains(text, `IdentityFile "/home/me/my keys/id_rsa"`) || !strings.Contains(text, "ProxyJump jump@bastion.example.com:2200") ||
		!strings.Contains(text, "LocalForward 0.0.0.0:16379 redis.internal:6379") || !strings.Contains(text, "RemoteForward 0.0.0.0:9000 localhost:3000") {
		t.Errorf("unexpected config:\n%s", text)
	}
	cfg, err := ParseConfig(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	pv := PreviewConfig(cfg, "rt", ProfileOptions{DefaultUser: "x", HomeDir: "/home/me"}, nil)
	if len(pv.Errors) != 0 {
		t.Fatalf("errors: %v", pv.Errors)
	}
	var out []config.TunnelProfile
	for _, c := range pv.Candidates {
		out = append(out, c.Profile)
	}
	compareRoundTrip(t, in, out)
}

func TestWriteConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "config")

	backup, err := WriteConfigFile(path, "Host a\n    HostName a\n", true)
	if err != nil || backup != "" {
		t.Fatalf("create: backup=%q err=%v", backup, err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm()&0077 != 0 {
		t.Errorf("config should not be group/world accessible: %v", info.Mode())
	}
	backup, err = WriteConfigFile(path, "Host b\n    HostName b\n", true)
	if err != nil || backup != path+".bak" {
		t.Fatalf("append: backup=%q err=%v", backup, err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "Host a\n    HostName a\n\nHost b\n    HostName b\n" {
		t.Errorf("appended content: %q", data)
	}
	old, _ := os.ReadFile(backup)
	if string(old) != "Host a\n    HostName a\n" {
		t.Errorf("backup content: %q", old)
	}
	backup2, err := WriteConfigFile(path, "Host c\n", false)
	if err != nil || backup2 == "" || backup2 == backup {
		t.Fatalf("overwrite: backup=%q err=%v", backup2, err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "Host c\n" {
		t.Errorf("overwrite content: %q", data)
	}
	cfg, err := LoadConfigFile(filepath.Join(dir, "missing"))
	if err != nil || len(cfg.Hosts()) != 0 {
		t.Errorf("missing file should give empty config: %v %v", cfg, err)
	}
}

func TestSanitizeAlias(t *testing.T) {
	for in, want := range map[string]string{"Postgres prod": "postgres-prod", "  ": "tunnel", "a*b?c": "a-b-c", "db.example.com": "db.example.com"} {
		if got := SanitizeAlias(in); got != want {
			t.Errorf("SanitizeAlias(%q) = %q, want %q", in, got, want)
		}
	}
}
