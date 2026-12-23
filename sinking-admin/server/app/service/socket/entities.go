package socket

const (
	GroupUser = "user" // 前台用户连接组

	// MessageRefresh 刷新消息列表
	MessageRefresh = "message.refresh"
)

// Message 前台 WebSocket 消息格式
type Message struct {
	Id   string      `json:"id"`
	Type string      `json:"type"`
	Data interface{} `json:"data"`
	Time int64       `json:"time"`
}
