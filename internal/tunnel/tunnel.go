package tunnel

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"

	"sshtunnel/internal/config"
	"sshtunnel/internal/stats"
)

type HostKeyCallback func(hostname string, remote net.Addr, key ssh.PublicKey) error
type PasswordCallback func(tunnelID string) (string, error)
type PassphraseCallback func(tunnelID string) (string, error)

type Tunnel struct {
	profile       config.TunnelProfile
	stats         *stats.Collector
	getPassword   PasswordCallback
	getPassphrase PassphraseCallback
	onHostKey     HostKeyCallback

	mu          sync.Mutex
	client      *ssh.Client
	listener    net.Listener
	ctx         context.Context
	cancel      context.CancelFunc
	running     bool
	activeConns sync.WaitGroup

	keepaliveInt  time.Duration
	reconnectWait time.Duration
	maxReconnect  time.Duration
	idleTimer     *time.Timer
}

func New(
	profile config.TunnelProfile,
	statsCollector *stats.Collector,
	getPassword PasswordCallback,
	getPassphrase PassphraseCallback,
	onHostKey HostKeyCallback,
	keepaliveInterval time.Duration,
) *Tunnel {
	return &Tunnel{
		profile:       profile,
		stats:         statsCollector,
		getPassword:   getPassword,
		getPassphrase: getPassphrase,
		onHostKey:     onHostKey,
		keepaliveInt:  keepaliveInterval,
		reconnectWait: 2 * time.Second,
		maxReconnect:  5 * time.Minute,
	}
}

func (t *Tunnel) Start() error {
	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		return nil
	}

	t.ctx, t.cancel = context.WithCancel(context.Background())
	t.running = true
	t.mu.Unlock()

	t.stats.SetStatus(t.profile.ID, stats.StatusConnecting)

	if t.profile.LazyConnect {
		return t.startListener()
	}

	if err := t.connect(); err != nil {
		t.stats.SetError(t.profile.ID, err.Error())
		return err
	}

	return t.startListener()
}

func (t *Tunnel) startListener() error {
	switch t.profile.ForwardType {
	case config.ForwardLocal:
		return t.startLocalForward()
	case config.ForwardRemote:
		return t.startRemoteForward()
	case config.ForwardDynamic:
		return t.startDynamicForward()
	default:
		return fmt.Errorf("unknown forward type: %s", t.profile.ForwardType)
	}
}

func (t *Tunnel) connect() error {
	cfg, err := t.buildSSHConfig()
	if err != nil {
		return err
	}

	addr := fmt.Sprintf("%s:%d", t.profile.SSHHost, t.profile.SSHPort)

	var client *ssh.Client
	if t.profile.JumpHost != "" {
		client, err = t.connectViaJump(cfg, addr)
	} else {
		client, err = ssh.Dial("tcp", addr, cfg)
	}

	if err != nil {
		return err
	}

	t.mu.Lock()
	t.client = client
	t.mu.Unlock()

	t.stats.SetStatus(t.profile.ID, stats.StatusConnected)

	go t.keepalive()

	return nil
}

func (t *Tunnel) connectViaJump(cfg *ssh.ClientConfig, targetAddr string) (*ssh.Client, error) {
	jumpAddr := fmt.Sprintf("%s:%d", t.profile.JumpHost, t.profile.JumpPort)
	jumpCfg := *cfg
	if t.profile.JumpUser != "" {
		jumpCfg.User = t.profile.JumpUser
	}

	jumpClient, err := ssh.Dial("tcp", jumpAddr, &jumpCfg)
	if err != nil {
		return nil, fmt.Errorf("jump host connection failed: %w", err)
	}

	conn, err := jumpClient.Dial("tcp", targetAddr)
	if err != nil {
		jumpClient.Close()
		return nil, fmt.Errorf("jump to target failed: %w", err)
	}

	ncc, chans, reqs, err := ssh.NewClientConn(conn, targetAddr, cfg)
	if err != nil {
		conn.Close()
		jumpClient.Close()
		return nil, err
	}

	return ssh.NewClient(ncc, chans, reqs), nil
}

func (t *Tunnel) buildSSHConfig() (*ssh.ClientConfig, error) {
	var authMethods []ssh.AuthMethod

	switch t.profile.AuthType {
	case config.AuthPassword:
		password, err := t.getPassword(t.profile.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get password: %w", err)
		}
		authMethods = append(authMethods, ssh.Password(password))

	case config.AuthKey:
		keyAuth, err := t.getKeyAuth()
		if err != nil {
			return nil, err
		}
		authMethods = append(authMethods, keyAuth)

	case config.AuthAgent:
		agentAuth, err := t.getAgentAuth()
		if err != nil {
			return nil, err
		}
		authMethods = append(authMethods, agentAuth)
	}

	hostKeyCallback, err := t.getHostKeyCallback()
	if err != nil {
		return nil, err
	}

	return &ssh.ClientConfig{
		User:            t.profile.SSHUser,
		Auth:            authMethods,
		HostKeyCallback: hostKeyCallback,
		Timeout:         30 * time.Second,
	}, nil
}

func (t *Tunnel) getKeyAuth() (ssh.AuthMethod, error) {
	keyPath := t.profile.KeyFile
	if keyPath == "" {
		homeDir, _ := os.UserHomeDir()
		keyPath = filepath.Join(homeDir, ".ssh", "id_rsa")
	}

	keyData, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read key file: %w", err)
	}

	var signer ssh.Signer

	signer, err = ssh.ParsePrivateKey(keyData)
	if err != nil {
		if _, ok := err.(*ssh.PassphraseMissingError); ok {
			passphrase, err := t.getPassphrase(t.profile.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to get passphrase: %w", err)
			}
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyData, []byte(passphrase))
			if err != nil {
				return nil, fmt.Errorf("failed to parse key with passphrase: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to parse key: %w", err)
		}
	}

	return ssh.PublicKeys(signer), nil
}

func (t *Tunnel) getAgentAuth() (ssh.AuthMethod, error) {
	socket := os.Getenv("SSH_AUTH_SOCK")
	if socket == "" {
		return nil, fmt.Errorf("SSH_AUTH_SOCK not set")
	}

	conn, err := net.Dial("unix", socket)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ssh-agent: %w", err)
	}

	agentClient := agent.NewClient(conn)
	return ssh.PublicKeysCallback(agentClient.Signers), nil
}

func (t *Tunnel) getHostKeyCallback() (ssh.HostKeyCallback, error) {
	if t.onHostKey != nil {
		return ssh.HostKeyCallback(t.onHostKey), nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ssh.InsecureIgnoreHostKey(), nil
	}

	knownHostsPath := filepath.Join(homeDir, ".ssh", "known_hosts")
	if _, err := os.Stat(knownHostsPath); os.IsNotExist(err) {
		os.MkdirAll(filepath.Dir(knownHostsPath), 0700)
		os.WriteFile(knownHostsPath, []byte{}, 0600)
	}

	callback, err := knownhosts.New(knownHostsPath)
	if err != nil {
		return ssh.InsecureIgnoreHostKey(), nil
	}

	return callback, nil
}

func (t *Tunnel) keepalive() {
	if t.keepaliveInt <= 0 {
		return // keepalive disabled
	}
	ticker := time.NewTicker(t.keepaliveInt)
	defer ticker.Stop()

	for {
		select {
		case <-t.ctx.Done():
			return
		case <-ticker.C:
			t.mu.Lock()
			client := t.client
			t.mu.Unlock()

			if client == nil {
				continue
			}

			start := time.Now()
			_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
			if err != nil {
				t.stats.SetError(t.profile.ID, fmt.Sprintf("keepalive failed: %v", err))
				if t.profile.AutoReconn {
					go t.reconnect()
				}
				return
			}
			latency := time.Since(start).Milliseconds()
			t.stats.SetLatency(t.profile.ID, latency)
		}
	}
}

func (t *Tunnel) reconnect() {
	wait := t.reconnectWait
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-time.After(wait):
		}

		t.stats.SetStatus(t.profile.ID, stats.StatusConnecting)
		t.stats.IncrementReconnect(t.profile.ID)

		t.mu.Lock()
		if t.client != nil {
			t.client.Close()
			t.client = nil
		}
		t.mu.Unlock()

		if err := t.connect(); err != nil {
			t.stats.SetError(t.profile.ID, err.Error())
			wait = wait * 2
			if wait > t.maxReconnect {
				wait = t.maxReconnect
			}
			continue
		}

		return
	}
}

func (t *Tunnel) startLocalForward() error {
	bindAddr := fmt.Sprintf("%s:%d", t.profile.LocalHost, t.profile.LocalPort)
	listener, err := net.Listen("tcp", bindAddr)
	if err != nil {
		return err
	}

	t.mu.Lock()
	t.listener = listener
	t.mu.Unlock()

	go t.acceptLocalConnections()
	return nil
}

func (t *Tunnel) acceptLocalConnections() {
	for {
		t.mu.Lock()
		listener := t.listener
		t.mu.Unlock()

		if listener == nil {
			return
		}

		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-t.ctx.Done():
				return
			default:
				continue
			}
		}

		t.activeConns.Add(1)
		t.stats.IncrementActiveConns(t.profile.ID)

		go t.handleLocalConnection(conn)
	}
}

func (t *Tunnel) handleLocalConnection(localConn net.Conn) {
	defer func() {
		localConn.Close()
		t.activeConns.Done()
		t.stats.DecrementActiveConns(t.profile.ID)
		t.checkIdleDisconnect()
	}()

	if t.profile.LazyConnect {
		t.mu.Lock()
		if t.client == nil {
			t.mu.Unlock()
			if err := t.connect(); err != nil {
				return
			}
		} else {
			t.mu.Unlock()
		}
	}

	t.mu.Lock()
	client := t.client
	t.mu.Unlock()

	if client == nil {
		return
	}

	remoteAddr := fmt.Sprintf("%s:%d", t.profile.RemoteHost, t.profile.RemotePort)
	remoteConn, err := client.Dial("tcp", remoteAddr)
	if err != nil {
		t.stats.SetError(t.profile.ID, fmt.Sprintf("remote dial failed: %v", err))
		return
	}
	defer remoteConn.Close()

	t.resetIdleTimer()
	t.bidirectionalCopy(localConn, remoteConn)
}

func (t *Tunnel) startRemoteForward() error {
	if t.profile.LazyConnect {
		if err := t.connect(); err != nil {
			return err
		}
	}

	t.mu.Lock()
	client := t.client
	t.mu.Unlock()

	if client == nil {
		return fmt.Errorf("not connected")
	}

	remoteAddr := fmt.Sprintf("%s:%d", t.profile.RemoteHost, t.profile.RemotePort)
	listener, err := client.Listen("tcp", remoteAddr)
	if err != nil {
		return err
	}

	t.mu.Lock()
	t.listener = listener
	t.mu.Unlock()

	go t.acceptRemoteConnections()
	return nil
}

func (t *Tunnel) acceptRemoteConnections() {
	for {
		t.mu.Lock()
		listener := t.listener
		t.mu.Unlock()

		if listener == nil {
			return
		}

		remoteConn, err := listener.Accept()
		if err != nil {
			select {
			case <-t.ctx.Done():
				return
			default:
				continue
			}
		}

		t.activeConns.Add(1)
		t.stats.IncrementActiveConns(t.profile.ID)

		go t.handleRemoteConnection(remoteConn)
	}
}

func (t *Tunnel) handleRemoteConnection(remoteConn net.Conn) {
	defer func() {
		remoteConn.Close()
		t.activeConns.Done()
		t.stats.DecrementActiveConns(t.profile.ID)
	}()

	localAddr := fmt.Sprintf("%s:%d", t.profile.LocalHost, t.profile.LocalPort)
	localConn, err := net.Dial("tcp", localAddr)
	if err != nil {
		return
	}
	defer localConn.Close()

	t.bidirectionalCopy(localConn, remoteConn)
}

func (t *Tunnel) startDynamicForward() error {
	bindAddr := fmt.Sprintf("%s:%d", t.profile.LocalHost, t.profile.LocalPort)
	listener, err := net.Listen("tcp", bindAddr)
	if err != nil {
		return err
	}

	t.mu.Lock()
	t.listener = listener
	t.mu.Unlock()

	go t.acceptSOCKSConnections()
	return nil
}

func (t *Tunnel) acceptSOCKSConnections() {
	for {
		t.mu.Lock()
		listener := t.listener
		t.mu.Unlock()

		if listener == nil {
			return
		}

		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-t.ctx.Done():
				return
			default:
				continue
			}
		}

		t.activeConns.Add(1)
		t.stats.IncrementActiveConns(t.profile.ID)

		go t.handleSOCKS5Connection(conn)
	}
}

func (t *Tunnel) handleSOCKS5Connection(conn net.Conn) {
	defer func() {
		conn.Close()
		t.activeConns.Done()
		t.stats.DecrementActiveConns(t.profile.ID)
	}()

	if t.profile.LazyConnect {
		t.mu.Lock()
		if t.client == nil {
			t.mu.Unlock()
			if err := t.connect(); err != nil {
				return
			}
		} else {
			t.mu.Unlock()
		}
	}

	buf := make([]byte, 2)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return
	}

	if buf[0] != 0x05 {
		return
	}

	nMethods := int(buf[1])
	methods := make([]byte, nMethods)
	if _, err := io.ReadFull(conn, methods); err != nil {
		return
	}

	conn.Write([]byte{0x05, 0x00})

	buf = make([]byte, 4)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return
	}

	if buf[0] != 0x05 || buf[1] != 0x01 {
		return
	}

	var host string
	var port int

	switch buf[3] {
	case 0x01: // IPv4
		ip := make([]byte, 4)
		if _, err := io.ReadFull(conn, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	case 0x03: // Domain
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(conn, lenBuf); err != nil {
			return
		}
		domain := make([]byte, lenBuf[0])
		if _, err := io.ReadFull(conn, domain); err != nil {
			return
		}
		host = string(domain)
	case 0x04: // IPv6
		ip := make([]byte, 16)
		if _, err := io.ReadFull(conn, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	default:
		return
	}

	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(conn, portBuf); err != nil {
		return
	}
	port = int(portBuf[0])<<8 | int(portBuf[1])

	t.mu.Lock()
	client := t.client
	t.mu.Unlock()

	if client == nil {
		conn.Write([]byte{0x05, 0x01, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}

	remoteConn, err := client.Dial("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		conn.Write([]byte{0x05, 0x05, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer remoteConn.Close()

	conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})

	t.bidirectionalCopy(conn, remoteConn)
}

func (t *Tunnel) bidirectionalCopy(c1, c2 net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	copy := func(dst, src net.Conn, addBytes func(int64)) {
		defer wg.Done()
		buf := make([]byte, 32*1024)
		for {
			n, err := src.Read(buf)
			if n > 0 {
				addBytes(int64(n))
				dst.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
	}

	go copy(c1, c2, func(n int64) { t.stats.AddBytesIn(t.profile.ID, n) })
	go copy(c2, c1, func(n int64) { t.stats.AddBytesOut(t.profile.ID, n) })

	wg.Wait()
}

func (t *Tunnel) resetIdleTimer() {
	if t.profile.IdleTimeout <= 0 {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.idleTimer != nil {
		t.idleTimer.Stop()
	}

	t.idleTimer = time.AfterFunc(time.Duration(t.profile.IdleTimeout)*time.Minute, func() {
		t.checkIdleDisconnect()
	})
}

func (t *Tunnel) checkIdleDisconnect() {
	if t.profile.IdleTimeout <= 0 {
		return
	}

	stats := t.stats.Get(t.profile.ID)
	if stats.ActiveConns == 0 && t.profile.LazyConnect {
		t.mu.Lock()
		if t.client != nil {
			t.client.Close()
			t.client = nil
		}
		t.mu.Unlock()
	}
}

func (t *Tunnel) Stop() {
	t.mu.Lock()
	if !t.running {
		t.mu.Unlock()
		return
	}
	t.running = false
	t.cancel()

	if t.listener != nil {
		t.listener.Close()
		t.listener = nil
	}

	if t.client != nil {
		t.client.Close()
		t.client = nil
	}

	if t.idleTimer != nil {
		t.idleTimer.Stop()
		t.idleTimer = nil
	}
	t.mu.Unlock()

	t.activeConns.Wait()
	t.stats.SetStatus(t.profile.ID, stats.StatusStopped)
}

func (t *Tunnel) IsRunning() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.running
}

func (t *Tunnel) Profile() config.TunnelProfile {
	return t.profile
}
