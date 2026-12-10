package stats

import (
	"sync"
	"testing"
	"time"
)

func TestCollectorBasics(t *testing.T) {
	c := NewCollector()

	stats := c.Get("tunnel-1")
	if stats.Status != StatusStopped {
		t.Errorf("Expected initial status 'stopped', got '%s'", stats.Status)
	}

	c.SetStatus("tunnel-1", StatusConnecting)
	stats = c.Get("tunnel-1")
	if stats.Status != StatusConnecting {
		t.Errorf("Expected status 'connecting', got '%s'", stats.Status)
	}

	c.SetStatus("tunnel-1", StatusConnected)
	stats = c.Get("tunnel-1")
	if stats.Status != StatusConnected {
		t.Errorf("Expected status 'connected', got '%s'", stats.Status)
	}
	if stats.StartedAt.IsZero() {
		t.Error("StartedAt should be set when connected")
	}
}

func TestBytesTracking(t *testing.T) {
	c := NewCollector()

	c.AddBytesIn("tunnel-1", 1000)
	c.AddBytesOut("tunnel-1", 500)

	stats := c.Get("tunnel-1")
	if stats.BytesIn != 1000 {
		t.Errorf("Expected BytesIn 1000, got %d", stats.BytesIn)
	}
	if stats.BytesOut != 500 {
		t.Errorf("Expected BytesOut 500, got %d", stats.BytesOut)
	}

	c.AddBytesIn("tunnel-1", 2000)
	c.AddBytesOut("tunnel-1", 1500)

	stats = c.Get("tunnel-1")
	if stats.BytesIn != 3000 {
		t.Errorf("Expected BytesIn 3000, got %d", stats.BytesIn)
	}
	if stats.BytesOut != 2000 {
		t.Errorf("Expected BytesOut 2000, got %d", stats.BytesOut)
	}
}

func TestConnectionTracking(t *testing.T) {
	c := NewCollector()

	c.IncrementActiveConns("tunnel-1")
	c.IncrementActiveConns("tunnel-1")
	c.IncrementActiveConns("tunnel-1")

	stats := c.Get("tunnel-1")
	if stats.ActiveConns != 3 {
		t.Errorf("Expected 3 active connections, got %d", stats.ActiveConns)
	}
	if stats.TotalConns != 3 {
		t.Errorf("Expected 3 total connections, got %d", stats.TotalConns)
	}

	c.DecrementActiveConns("tunnel-1")
	c.DecrementActiveConns("tunnel-1")

	stats = c.Get("tunnel-1")
	if stats.ActiveConns != 1 {
		t.Errorf("Expected 1 active connection, got %d", stats.ActiveConns)
	}
	if stats.TotalConns != 3 {
		t.Errorf("Total connections should still be 3, got %d", stats.TotalConns)
	}
}

func TestErrorTracking(t *testing.T) {
	c := NewCollector()

	c.SetError("tunnel-1", "connection refused")

	stats := c.Get("tunnel-1")
	if stats.Status != StatusError {
		t.Errorf("Expected status 'error', got '%s'", stats.Status)
	}
	if stats.LastError != "connection refused" {
		t.Errorf("Expected LastError 'connection refused', got '%s'", stats.LastError)
	}
	if stats.LastErrorAt.IsZero() {
		t.Error("LastErrorAt should be set")
	}
}

func TestLatency(t *testing.T) {
	c := NewCollector()

	c.SetLatency("tunnel-1", 42)

	stats := c.Get("tunnel-1")
	if stats.LatencyMs != 42 {
		t.Errorf("Expected LatencyMs 42, got %d", stats.LatencyMs)
	}

	c.SetLatency("tunnel-1", 100)
	stats = c.Get("tunnel-1")
	if stats.LatencyMs != 100 {
		t.Errorf("Expected LatencyMs 100, got %d", stats.LatencyMs)
	}
}

func TestReconnectCount(t *testing.T) {
	c := NewCollector()

	c.IncrementReconnect("tunnel-1")
	c.IncrementReconnect("tunnel-1")
	c.IncrementReconnect("tunnel-1")

	stats := c.Get("tunnel-1")
	if stats.ReconnectCount != 3 {
		t.Errorf("Expected ReconnectCount 3, got %d", stats.ReconnectCount)
	}
}

func TestUptime(t *testing.T) {
	c := NewCollector()

	c.SetStatus("tunnel-1", StatusConnected)

	time.Sleep(100 * time.Millisecond)

	stats := c.Get("tunnel-1")
	if stats.UptimeSeconds < 0 {
		t.Errorf("Expected non-negative uptime, got %d", stats.UptimeSeconds)
	}

	c.SetStatus("tunnel-1", StatusStopped)
	stats = c.Get("tunnel-1")
	if stats.UptimeSeconds != 0 {
		t.Errorf("Expected UptimeSeconds 0 after stop, got %d", stats.UptimeSeconds)
	}
}

func TestReset(t *testing.T) {
	c := NewCollector()

	c.SetStatus("tunnel-1", StatusConnected)
	c.AddBytesIn("tunnel-1", 1000)
	c.AddBytesOut("tunnel-1", 500)
	c.IncrementActiveConns("tunnel-1")

	c.Reset("tunnel-1")

	stats := c.Get("tunnel-1")
	if stats.Status != StatusStopped {
		t.Errorf("Expected status 'stopped' after reset, got '%s'", stats.Status)
	}
	if stats.BytesIn != 0 {
		t.Errorf("Expected BytesIn 0 after reset, got %d", stats.BytesIn)
	}
	if stats.ActiveConns != 0 {
		t.Errorf("Expected ActiveConns 0 after reset, got %d", stats.ActiveConns)
	}
}

func TestGetAll(t *testing.T) {
	c := NewCollector()

	c.SetStatus("tunnel-1", StatusConnected)
	c.SetStatus("tunnel-2", StatusConnecting)
	c.SetStatus("tunnel-3", StatusError)

	all := c.GetAll()

	if len(all) != 3 {
		t.Errorf("Expected 3 tunnels, got %d", len(all))
	}

	if all["tunnel-1"].Status != StatusConnected {
		t.Errorf("Expected tunnel-1 connected, got %s", all["tunnel-1"].Status)
	}
	if all["tunnel-2"].Status != StatusConnecting {
		t.Errorf("Expected tunnel-2 connecting, got %s", all["tunnel-2"].Status)
	}
	if all["tunnel-3"].Status != StatusError {
		t.Errorf("Expected tunnel-3 error, got %s", all["tunnel-3"].Status)
	}
}

func TestDelete(t *testing.T) {
	c := NewCollector()

	c.SetStatus("tunnel-1", StatusConnected)
	c.AddBytesIn("tunnel-1", 1000)

	c.Delete("tunnel-1")

	stats := c.Get("tunnel-1")
	if stats.Status != StatusStopped {
		t.Errorf("Expected status 'stopped' after delete (new entry), got '%s'", stats.Status)
	}
	if stats.BytesIn != 0 {
		t.Errorf("Expected BytesIn 0 after delete, got %d", stats.BytesIn)
	}
}

func TestConcurrentAccess(t *testing.T) {
	c := NewCollector()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(4)

		go func() {
			defer wg.Done()
			c.AddBytesIn("tunnel-1", 100)
		}()

		go func() {
			defer wg.Done()
			c.AddBytesOut("tunnel-1", 50)
		}()

		go func() {
			defer wg.Done()
			c.IncrementActiveConns("tunnel-1")
			c.DecrementActiveConns("tunnel-1")
		}()

		go func() {
			defer wg.Done()
			c.Get("tunnel-1")
		}()
	}

	wg.Wait()

	stats := c.Get("tunnel-1")
	if stats.BytesIn != 10000 {
		t.Errorf("Expected BytesIn 10000, got %d", stats.BytesIn)
	}
	if stats.BytesOut != 5000 {
		t.Errorf("Expected BytesOut 5000, got %d", stats.BytesOut)
	}
}
