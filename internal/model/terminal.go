// Package model 定义 SSHPad 的核心数据结构。
package model

// TerminalData 终端输出数据事件负载。
type TerminalData struct {
	SessionID string `json:"sessionId"`
	Data      string `json:"data"`
}

// TerminalExit 终端会话结束事件负载。
type TerminalExit struct {
	SessionID string `json:"sessionId"`
	Message   string `json:"message"`
}
