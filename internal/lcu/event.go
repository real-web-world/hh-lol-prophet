package lcu

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"net/http"
	"net/url"

	"github.com/gorilla/websocket"
)

// Event LCU WebSocket 事件。
type Event struct {
	URI  string    `json:"uri"`
	Data jsonx.Raw `json:"data"`
}

// EventClient LCU 事件订阅客户端。
type EventClient struct {
	port  int
	token string
	conn  *websocket.Conn
}

// NewEventClient 创建事件订阅客户端。
func NewEventClient(port int, token string) *EventClient {
	return &EventClient{port: port, token: token}
}

// Connect 建立 WSS 连接并订阅所有 JSON API 事件。
func (e *EventClient) Connect(ctx context.Context) error {
	dialer := websocket.Dialer{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // LCU 自签名证书
	}
	u := fmt.Sprintf("wss://%s:%d/", Host, e.port)
	header := http.Header{}
	header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString(
		[]byte(AuthUserName+":"+e.token)))
	parsed, err := url.Parse(u)
	if err != nil {
		return err
	}
	conn, _, err := dialer.DialContext(ctx, parsed.String(), header)
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[5, "OnJsonApiEvent"]`)); err != nil {
		_ = conn.Close()
		return err
	}
	e.conn = conn
	return nil
}

// Close 关闭连接。
func (e *EventClient) Close() error {
	if e.conn == nil {
		return nil
	}
	return e.conn.Close()
}

// ReadEvent 读取下一个事件，遇到连接关闭或 context 取消时返回错误。
func (e *EventClient) ReadEvent(ctx context.Context) (Event, error) {
	if e.conn == nil {
		return Event{}, fmt.Errorf("事件连接未建立")
	}
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = e.conn.Close()
		case <-done:
		}
	}()
	defer close(done)

	msgType, message, err := e.conn.ReadMessage()
	if err != nil {
		return Event{}, err
	}
	if msgType != websocket.TextMessage {
		return Event{}, nil
	}
	return parseEvent(message)
}

// parseEvent 健壮解析 LCU 事件帧，兼容 [8,"OnJsonApiEvent",{...}] 及空白字符。
func parseEvent(message []byte) (Event, error) {
	var frame []jsonx.Raw
	if err := jsonx.Unmarshal(message, &frame); err != nil {
		return Event{}, err
	}
	if len(frame) < 3 {
		return Event{}, nil // 订阅确认等控制帧
	}
	var eventType string
	if err := jsonx.Unmarshal(frame[1], &eventType); err != nil || eventType != "OnJsonApiEvent" {
		return Event{}, nil
	}
	var ev Event
	if err := jsonx.Unmarshal(frame[2], &ev); err != nil {
		return Event{}, err
	}
	return ev, nil
}
