package model

// StreamEvent 远程流式任务（Docker 日志、镜像拉取）的推送负载。
type StreamEvent struct {
	StreamID string `json:"streamId"`
	Kind     string `json:"kind"`
	Data     string `json:"data"`
	Done     bool   `json:"done"`
	Error    string `json:"error"`
}
