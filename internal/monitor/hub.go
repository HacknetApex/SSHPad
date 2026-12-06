package monitor

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/store"
)

const (
	// SettingKey 监控刷新频率（秒）在设置表中的键名。
	SettingKey = "monitor.interval"
	// DefaultInterval 默认刷新频率（秒）。
	DefaultInterval = 3
	// MaxConcurrency 单轮采集允许的最大并发连接数。
	MaxConcurrency = 6
)

// Hub 按设置的频率定时采集所有已保存连接的指标，并通过事件主动推送给前端。
// 前端只监听事件更新界面，不再使用 setInterval 轮询。
type Hub struct {
	store     *store.Store
	collector *Collector
	emit      func(name string, data ...any) bool

	mu         sync.Mutex
	running    bool
	stop       chan struct{}
	lastOnline map[int64]int64
}

// NewHub 创建监控调度中心。
func NewHub(s *store.Store, c *Collector, emit func(name string, data ...any) bool) *Hub {
	return &Hub{
		store:      s,
		collector:  c,
		emit:       emit,
		lastOnline: make(map[int64]int64),
	}
}

// Interval 返回当前配置的刷新频率（秒），0 表示关闭采集。
func (h *Hub) Interval() int {
	value, err := h.store.GetSetting(context.Background(), SettingKey)
	if err != nil || value == "" {
		return DefaultInterval
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return DefaultInterval
	}
	return n
}

// Start 启动定时采集循环。
func (h *Hub) Start() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.running {
		return
	}
	h.running = true
	h.stop = make(chan struct{})
	go h.loop(h.stop, h.Interval())
}

// SetInterval 持久化新的刷新频率并重启采集循环，0 表示关闭。
func (h *Hub) SetInterval(seconds int) error {
	if seconds < 0 || seconds > 3600 {
		return fmt.Errorf("刷新频率必须在 0-3600 秒之间")
	}
	if err := h.store.SetSetting(context.Background(), SettingKey, strconv.Itoa(seconds)); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.running {
		return nil
	}
	close(h.stop)
	h.stop = make(chan struct{})
	go h.loop(h.stop, seconds)
	return nil
}

// Stop 停止采集循环。
func (h *Hub) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.running {
		return
	}
	h.running = false
	close(h.stop)
}

func (h *Hub) loop(stop chan struct{}, seconds int) {
	if seconds <= 0 {
		return
	}
	ticker := time.NewTicker(time.Duration(seconds) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			h.collectAll()
		}
	}
}

func (h *Hub) collectAll() {
	conns, err := h.store.List(context.Background())
	if err != nil {
		return
	}
	sem := make(chan struct{}, MaxConcurrency)
	var wg sync.WaitGroup
	for _, conn := range conns {
		wg.Add(1)
		sem <- struct{}{}
		go func(id int64) {
			defer wg.Done()
			defer func() { <-sem }()
			h.collectOne(id)
		}(conn.ID)
	}
	wg.Wait()
}

func (h *Hub) collectOne(connectionID int64) {
	m, err := h.collector.GetMetrics(connectionID)
	if err != nil {
		h.emitUpdate(model.MonitorUpdate{
			ConnectionID: connectionID,
			Online:       false,
			LastOnline:   h.lastOnlineAt(connectionID),
			Error:        err.Error(),
		})
		return
	}
	now := time.Now().UnixMilli()
	h.setLastOnline(connectionID, now)
	h.emitUpdate(model.MonitorUpdate{
		ConnectionID: connectionID,
		Online:       true,
		LastOnline:   now,
		Metrics:      m,
	})
}

func (h *Hub) emitUpdate(update model.MonitorUpdate) {
	if h.emit != nil {
		h.emit("monitor:metrics", update)
	}
}

func (h *Hub) lastOnlineAt(connectionID int64) int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.lastOnline[connectionID]
}

func (h *Hub) setLastOnline(connectionID int64, at int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastOnline[connectionID] = at
}
