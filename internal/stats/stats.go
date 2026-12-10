package stats

import (
	"sync"
	"sync/atomic"
	"time"
)

type Status string

const (
	StatusStopped    Status = "stopped"
	StatusConnecting Status = "connecting"
	StatusConnected  Status = "connected"
	StatusError      Status = "error"
)

type TunnelStats struct {
	ID             string    `json:"id"`
	Status         Status    `json:"status"`
	BytesIn        int64     `json:"bytesIn"`
	BytesOut       int64     `json:"bytesOut"`
	ActiveConns    int32     `json:"activeConnections"`
	TotalConns     int64     `json:"totalConnections"`
	StartedAt      time.Time `json:"startedAt,omitempty"`
	LastError      string    `json:"lastError,omitempty"`
	LastErrorAt    time.Time `json:"lastErrorAt,omitempty"`
	LatencyMs      int64     `json:"latencyMs"`
	ReconnectCount int32     `json:"reconnectCount"`
	UptimeSeconds  int64     `json:"uptimeSeconds"`
}

type statsData struct {
	mu             sync.RWMutex
	status         Status
	bytesIn        int64
	bytesOut       int64
	activeConns    int32
	totalConns     int64
	startedAt      time.Time
	lastError      string
	lastErrorAt    time.Time
	latencyMs      int64
	reconnectCount int32
}

type Collector struct {
	mu    sync.RWMutex
	stats map[string]*statsData
}

func NewCollector() *Collector {
	return &Collector{
		stats: make(map[string]*statsData),
	}
}

func (c *Collector) getOrCreate(id string) *statsData {
	c.mu.RLock()
	s, ok := c.stats[id]
	c.mu.RUnlock()

	if ok {
		return s
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if s, ok := c.stats[id]; ok {
		return s
	}

	s = &statsData{status: StatusStopped}
	c.stats[id] = s
	return s
}

func (c *Collector) SetStatus(id string, status Status) {
	s := c.getOrCreate(id)
	s.mu.Lock()
	defer s.mu.Unlock()

	s.status = status
	if status == StatusConnected && s.startedAt.IsZero() {
		s.startedAt = time.Now()
	}
	if status == StatusStopped {
		s.startedAt = time.Time{}
	}
}

func (c *Collector) SetError(id string, err string) {
	s := c.getOrCreate(id)
	s.mu.Lock()
	defer s.mu.Unlock()

	s.status = StatusError
	s.lastError = err
	s.lastErrorAt = time.Now()
}

func (c *Collector) AddBytesIn(id string, n int64) {
	s := c.getOrCreate(id)
	atomic.AddInt64(&s.bytesIn, n)
}

func (c *Collector) AddBytesOut(id string, n int64) {
	s := c.getOrCreate(id)
	atomic.AddInt64(&s.bytesOut, n)
}

func (c *Collector) IncrementActiveConns(id string) {
	s := c.getOrCreate(id)
	atomic.AddInt32(&s.activeConns, 1)
	atomic.AddInt64(&s.totalConns, 1)
}

func (c *Collector) DecrementActiveConns(id string) {
	s := c.getOrCreate(id)
	atomic.AddInt32(&s.activeConns, -1)
}

func (c *Collector) SetLatency(id string, ms int64) {
	s := c.getOrCreate(id)
	atomic.StoreInt64(&s.latencyMs, ms)
}

func (c *Collector) IncrementReconnect(id string) {
	s := c.getOrCreate(id)
	atomic.AddInt32(&s.reconnectCount, 1)
}

func (c *Collector) Reset(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.stats[id] = &statsData{status: StatusStopped}
}

func (c *Collector) Get(id string) TunnelStats {
	s := c.getOrCreate(id)
	s.mu.RLock()
	defer s.mu.RUnlock()

	var uptime int64
	if !s.startedAt.IsZero() {
		uptime = int64(time.Since(s.startedAt).Seconds())
	}

	return TunnelStats{
		ID:             id,
		Status:         s.status,
		BytesIn:        atomic.LoadInt64(&s.bytesIn),
		BytesOut:       atomic.LoadInt64(&s.bytesOut),
		ActiveConns:    atomic.LoadInt32(&s.activeConns),
		TotalConns:     atomic.LoadInt64(&s.totalConns),
		StartedAt:      s.startedAt,
		LastError:      s.lastError,
		LastErrorAt:    s.lastErrorAt,
		LatencyMs:      atomic.LoadInt64(&s.latencyMs),
		ReconnectCount: atomic.LoadInt32(&s.reconnectCount),
		UptimeSeconds:  uptime,
	}
}

func (c *Collector) GetAll() map[string]TunnelStats {
	c.mu.RLock()
	ids := make([]string, 0, len(c.stats))
	for id := range c.stats {
		ids = append(ids, id)
	}
	c.mu.RUnlock()

	result := make(map[string]TunnelStats)
	for _, id := range ids {
		result[id] = c.Get(id)
	}
	return result
}

func (c *Collector) Delete(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.stats, id)
}
