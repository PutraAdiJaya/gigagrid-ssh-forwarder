package tunnel

import (
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"sshtunnel/internal/config"
	"sshtunnel/internal/stats"
)

func TestTunnelLocalListenerBinding(t *testing.T) {
	profile := config.TunnelProfile{
		ID:          "test-tunnel",
		Name:        "Test Tunnel",
		SSHHost:     "nonexistent.example.com",
		SSHPort:     22,
		SSHUser:     "user",
		AuthType:    config.AuthKey,
		ForwardType: config.ForwardLocal,
		LocalHost:   "127.0.0.1",
		LocalPort:   0,
		RemoteHost:  "db.internal",
		RemotePort:  5432,
		LazyConnect: true,
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to get random port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	profile.LocalPort = port

	statsCollector := stats.NewCollector()

	tunnel := New(
		profile,
		statsCollector,
		func(id string) (string, error) { return "", fmt.Errorf("no password") },
		func(id string) (string, error) { return "", fmt.Errorf("no passphrase") },
		nil,
		60*time.Second,
	)

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
	if err == nil {
		conn.Close()
		t.Fatal("Expected connection to fail before tunnel start")
	}

	err = tunnel.Start()
	if err != nil {
		t.Fatalf("Failed to start tunnel: %v", err)
	}
	defer tunnel.Stop()

	conn, err = net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
	if err != nil {
		t.Fatalf("Failed to connect to local listener: %v", err)
	}
	conn.Close()
}

func TestTunnelStopCleanup(t *testing.T) {
	profile := config.TunnelProfile{
		ID:          "stop-test",
		Name:        "Stop Test",
		SSHHost:     "nonexistent.example.com",
		SSHPort:     22,
		SSHUser:     "user",
		AuthType:    config.AuthKey,
		ForwardType: config.ForwardLocal,
		LocalHost:   "127.0.0.1",
		LocalPort:   0,
		RemoteHost:  "db.internal",
		RemotePort:  5432,
		LazyConnect: true,
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to get random port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	profile.LocalPort = port

	statsCollector := stats.NewCollector()

	tunnel := New(
		profile,
		statsCollector,
		func(id string) (string, error) { return "", fmt.Errorf("no password") },
		func(id string) (string, error) { return "", fmt.Errorf("no passphrase") },
		nil,
		60*time.Second,
	)

	err = tunnel.Start()
	if err != nil {
		t.Fatalf("Failed to start tunnel: %v", err)
	}

	if !tunnel.IsRunning() {
		t.Error("Expected tunnel to be running")
	}

	tunnel.Stop()

	if tunnel.IsRunning() {
		t.Error("Expected tunnel to not be running after stop")
	}

	tunnelStats := statsCollector.Get("stop-test")
	if tunnelStats.Status != stats.StatusStopped {
		t.Errorf("Expected status 'stopped', got '%s'", tunnelStats.Status)
	}

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
	if err == nil {
		conn.Close()
		t.Fatal("Expected connection to fail after tunnel stop")
	}
}

func TestBidirectionalCopy(t *testing.T) {
	server, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Close()

	serverAddr := server.Addr().String()

	done := make(chan struct{})
	go func() {
		conn, err := server.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		buf := make([]byte, 1024)
		n, _ := conn.Read(buf)
		conn.Write([]byte("ECHO: " + string(buf[:n])))
		close(done)
	}()

	client, err := net.Dial("tcp", serverAddr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer client.Close()

	_, err = client.Write([]byte("Hello"))
	if err != nil {
		t.Fatalf("Failed to write: %v", err)
	}

	buf := make([]byte, 1024)
	n, err := client.Read(buf)
	if err != nil && err != io.EOF {
		t.Fatalf("Failed to read: %v", err)
	}

	response := string(buf[:n])
	if response != "ECHO: Hello" {
		t.Errorf("Expected 'ECHO: Hello', got '%s'", response)
	}

	<-done
}

func TestTunnelDoubleStart(t *testing.T) {
	profile := config.TunnelProfile{
		ID:          "double-start",
		Name:        "Double Start Test",
		SSHHost:     "nonexistent.example.com",
		SSHPort:     22,
		SSHUser:     "user",
		AuthType:    config.AuthKey,
		ForwardType: config.ForwardLocal,
		LocalHost:   "127.0.0.1",
		LocalPort:   0,
		RemoteHost:  "db.internal",
		RemotePort:  5432,
		LazyConnect: true,
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to get random port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	profile.LocalPort = port

	statsCollector := stats.NewCollector()

	tunnel := New(
		profile,
		statsCollector,
		func(id string) (string, error) { return "", fmt.Errorf("no password") },
		func(id string) (string, error) { return "", fmt.Errorf("no passphrase") },
		nil,
		60*time.Second,
	)

	err = tunnel.Start()
	if err != nil {
		t.Fatalf("First start failed: %v", err)
	}
	defer tunnel.Stop()

	err = tunnel.Start()
	if err != nil {
		t.Fatalf("Second start should not fail: %v", err)
	}
}

func TestTunnelDoubleStop(t *testing.T) {
	profile := config.TunnelProfile{
		ID:          "double-stop",
		Name:        "Double Stop Test",
		SSHHost:     "nonexistent.example.com",
		SSHPort:     22,
		SSHUser:     "user",
		AuthType:    config.AuthKey,
		ForwardType: config.ForwardLocal,
		LocalHost:   "127.0.0.1",
		LocalPort:   0,
		RemoteHost:  "db.internal",
		RemotePort:  5432,
		LazyConnect: true,
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to get random port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	profile.LocalPort = port

	statsCollector := stats.NewCollector()

	tunnel := New(
		profile,
		statsCollector,
		func(id string) (string, error) { return "", fmt.Errorf("no password") },
		func(id string) (string, error) { return "", fmt.Errorf("no passphrase") },
		nil,
		60*time.Second,
	)

	err = tunnel.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	tunnel.Stop()
	tunnel.Stop()
}

func TestProfileAccessor(t *testing.T) {
	profile := config.TunnelProfile{
		ID:   "accessor-test",
		Name: "Accessor Test",
	}

	statsCollector := stats.NewCollector()

	tunnel := New(
		profile,
		statsCollector,
		nil,
		nil,
		nil,
		60*time.Second,
	)

	retrieved := tunnel.Profile()
	if retrieved.ID != "accessor-test" {
		t.Errorf("Expected ID 'accessor-test', got '%s'", retrieved.ID)
	}
	if retrieved.Name != "Accessor Test" {
		t.Errorf("Expected Name 'Accessor Test', got '%s'", retrieved.Name)
	}
}
