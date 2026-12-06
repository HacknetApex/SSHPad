package monitor

import "testing"

func TestParseMetrics(t *testing.T) {
	sample := `###STAT
cpu  100 0 100 800 0 0 0 0 0 0
###MEM
MemTotal:        1000000 kB
MemFree:          100000 kB
MemAvailable:     400000 kB
Buffers:           10000 kB
###DISK
/dev/sda1        1000      500      500  50% /
###LOAD
0.50 1.00 1.50 1/100 1234
###UPTIME
3600.50 7200.00`

	m := parseMetrics(sample)

	if m.CPUTotal != 1000 || m.CPUIdle != 800 {
		t.Fatalf("CPU 采样解析错误: total=%d idle=%d", m.CPUTotal, m.CPUIdle)
	}
	if m.MemTotalKB != 1000000 || m.MemUsedKB != 600000 || m.MemPercent != 60 {
		t.Fatalf("内存解析错误: total=%d used=%d percent=%v", m.MemTotalKB, m.MemUsedKB, m.MemPercent)
	}
	if m.DiskTotalKB != 1000 || m.DiskUsedKB != 500 || m.DiskPercent != 50 {
		t.Fatalf("磁盘解析错误: total=%d used=%d percent=%v", m.DiskTotalKB, m.DiskUsedKB, m.DiskPercent)
	}
	if m.Load1 != 0.5 || m.Load5 != 1 || m.Load15 != 1.5 {
		t.Fatalf("负载解析错误: %v %v %v", m.Load1, m.Load5, m.Load15)
	}
	if m.UptimeSeconds != 3600 {
		t.Fatalf("运行时间解析错误: %d", m.UptimeSeconds)
	}
}

func TestPanelCommandsNotEmpty(t *testing.T) {
	commands := PanelCommands()
	if len(commands) == 0 {
		t.Fatal("面板安装命令不应为空")
	}
	for _, c := range commands {
		if c.Name == "" || c.Command == "" {
			t.Fatalf("面板命令缺少必要字段: %+v", c)
		}
	}
}
