package services

import (
	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/monitor"
)

// MonitorService 提供服务器监控、进程与服务管理能力。
type MonitorService struct {
	collector *monitor.Collector
	hub       *monitor.Hub
}

// NewMonitorService 创建监控服务。
func NewMonitorService(c *monitor.Collector, h *monitor.Hub) *MonitorService {
	return &MonitorService{collector: c, hub: h}
}

// GetMonitorInterval 返回监控刷新频率（秒），0 表示关闭。
func (s *MonitorService) GetMonitorInterval() int {
	return s.hub.Interval()
}

// SetMonitorInterval 保存监控刷新频率（秒），0 表示关闭。
func (s *MonitorService) SetMonitorInterval(seconds int) error {
	return s.hub.SetInterval(seconds)
}

// GetMetrics 采集一次实时监控指标。
func (s *MonitorService) GetMetrics(connectionID int64) (model.ServerMetrics, error) {
	return s.collector.GetMetrics(connectionID)
}

// GetSystemInfo 获取系统信息。
func (s *MonitorService) GetSystemInfo(connectionID int64) (model.SystemInfo, error) {
	return s.collector.GetSystemInfo(connectionID)
}

// ListProcesses 获取进程列表。
func (s *MonitorService) ListProcesses(connectionID int64) ([]model.ProcessInfo, error) {
	return s.collector.ListProcesses(connectionID)
}

// KillProcess 结束指定进程。
func (s *MonitorService) KillProcess(connectionID int64, pid int) (string, error) {
	return s.collector.KillProcess(connectionID, pid)
}

// ListServices 查询常见服务状态。
func (s *MonitorService) ListServices(connectionID int64) ([]model.ServiceInfo, error) {
	return s.collector.ListServices(connectionID)
}

// ControlService 启动 / 停止 / 重启服务。
func (s *MonitorService) ControlService(connectionID int64, name string, action string) (string, error) {
	return s.collector.ControlService(connectionID, name, action)
}

// ListPanelCommands 返回常见面板的一键安装命令。
func (s *MonitorService) ListPanelCommands() []model.PanelCommand {
	return monitor.PanelCommands()
}
