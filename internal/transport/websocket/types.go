package websocket

type BatchEventItem struct {
	Topic   string `json:"topic"`
	Payload any    `json:"payload,omitempty"`
	TS      int64  `json:"ts"`
}

type OutboundMessage struct {
	Type    string           `json:"type"` // "event", "event_batch", "snapshot", "ack", "error", "pong"
	Topic   string           `json:"topic,omitempty"`
	Topics  []string         `json:"topics,omitempty"`
	Payload any              `json:"payload,omitempty"`
	Items   []BatchEventItem `json:"items,omitempty"`
	Error   *Error           `json:"error,omitempty"`
	TS      int64            `json:"ts"` // Unix milliseconds
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type InboundMessage struct {
	Op           string   `json:"op"` // "subscribe", "unsubscribe", "ping"
	Topics       []string `json:"topics,omitempty"`
	SkipSnapshot bool     `json:"skip_snapshot,omitempty"`
}
