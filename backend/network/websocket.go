package network

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

// WSConnectOptions mirrors common wscat -c options.
type WSConnectOptions struct {
	URL                string            `json:"url"`
	Headers            map[string]string `json:"headers"`
	Origin             string            `json:"origin"`
	Subprotocols       []string          `json:"subprotocols"`
	BasicAuth          string            `json:"basicAuth"`
	InsecureSkipVerify bool              `json:"insecureSkipVerify"`
	ShowPingPong       bool              `json:"showPingPong"`
	EnableSlash        bool              `json:"enableSlash"`
}

// WSEvent is emitted to the frontend via Wails runtime events ("ws:event").
type WSEvent struct {
	Type      string `json:"type"` // connected | listening | client_connected | message | ping | pong | closed | error | info
	Direction string `json:"direction"`
	Data      string `json:"data"`
	Timestamp string `json:"timestamp"`
}

// WebSocketService provides wscat-style WebSocket client and server testing.
type WebSocketService struct {
	ctx          context.Context
	mu           sync.Mutex
	mode         string // "" | "client" | "server"
	clientConn   *websocket.Conn
	server       *http.Server
	serverConns  map[*websocket.Conn]bool
	showPingPong bool
	enableSlash  bool
}

// NewWebSocketService creates a new WebSocketService.
func NewWebSocketService() *WebSocketService {
	return &WebSocketService{
		serverConns: make(map[*websocket.Conn]bool),
	}
}

// SetContext stores the Wails runtime context for event emission.
func (s *WebSocketService) SetContext(ctx context.Context) {
	s.ctx = ctx
}

func (s *WebSocketService) emit(eventType, direction, data string) {
	if s.ctx == nil {
		return
	}
	wailsrt.EventsEmit(s.ctx, "ws:event", WSEvent{
		Type:      eventType,
		Direction: direction,
		Data:      data,
		Timestamp: time.Now().Format("15:04:05.000"),
	})
}

// Connect establishes a WebSocket client connection (wscat -c).
func (s *WebSocketService) Connect(opts WSConnectOptions) error {
	target := strings.TrimSpace(opts.URL)
	if target == "" {
		return fmt.Errorf("请输入 WebSocket URL（如 ws:// 或 wss://）")
	}
	if !strings.HasPrefix(target, "ws://") && !strings.HasPrefix(target, "wss://") {
		target = "ws://" + target
	}

	_ = s.Disconnect()

	hdr := http.Header{}
	for k, v := range opts.Headers {
		if strings.TrimSpace(k) != "" {
			hdr.Set(k, v)
		}
	}
	if strings.TrimSpace(opts.Origin) != "" {
		hdr.Set("Origin", strings.TrimSpace(opts.Origin))
	}
	if strings.TrimSpace(opts.BasicAuth) != "" {
		encoded := base64.StdEncoding.EncodeToString([]byte(opts.BasicAuth))
		hdr.Set("Authorization", "Basic "+encoded)
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
		Subprotocols:     opts.Subprotocols,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: opts.InsecureSkipVerify, // #nosec G402 - explicit user option (-n/--no-check)
		},
	}

	conn, resp, err := dialer.Dial(target, hdr)
	if err != nil {
		if resp != nil {
			return fmt.Errorf("连接失败 (%s): %w", resp.Status, err)
		}
		return fmt.Errorf("连接失败: %w", err)
	}

	s.mu.Lock()
	s.mode = "client"
	s.clientConn = conn
	s.showPingPong = opts.ShowPingPong
	s.enableSlash = opts.EnableSlash
	s.mu.Unlock()

	sub := conn.Subprotocol()
	info := fmt.Sprintf("已连接到 %s", target)
	if sub != "" {
		info += fmt.Sprintf(" (Subprotocol: %s)", sub)
	}
	s.emit("connected", "system", info)

	conn.SetPingHandler(func(appData string) error {
		if s.showPingPong {
			s.emit("ping", "in", fmt.Sprintf("收到 Ping 帧%s", formatFrameData(appData)))
		}
		return conn.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(5*time.Second))
	})

	conn.SetPongHandler(func(appData string) error {
		if s.showPingPong {
			s.emit("pong", "in", fmt.Sprintf("收到 Pong 帧%s", formatFrameData(appData)))
		}
		return nil
	})

	go s.readClientLoop(conn)
	return nil
}

func formatFrameData(d string) string {
	if d == "" {
		return ""
	}
	return ": " + d
}

func (s *WebSocketService) readClientLoop(conn *websocket.Conn) {
	defer func() {
		s.mu.Lock()
		if s.clientConn == conn {
			s.clientConn = nil
			s.mode = ""
		}
		s.mu.Unlock()
		_ = conn.Close()
	}()

	for {
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				s.emit("closed", "system", "连接已正常关闭")
			} else {
				s.emit("closed", "system", fmt.Sprintf("连接已断开: %v", err))
			}
			return
		}
		if msgType == websocket.BinaryMessage {
			s.emit("message", "in", fmt.Sprintf("[Binary %d bytes] %s", len(msg), string(msg)))
		} else {
			s.emit("message", "in", string(msg))
		}
	}
}

// Listen starts a local WebSocket server on the specified port (wscat -l).
func (s *WebSocketService) Listen(port int, showPingPong bool) error {
	if port <= 0 || port > 65535 {
		return fmt.Errorf("端口号需在 1 ~ 65535 之间")
	}

	_ = s.Disconnect()

	addr := fmt.Sprintf("0.0.0.0:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("监听端口 %d 失败: %w", port, err)
	}

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			s.emit("error", "system", fmt.Sprintf("握手升级失败: %v", err))
			return
		}

		s.mu.Lock()
		s.serverConns[conn] = true
		s.mu.Unlock()

		s.emit("client_connected", "system", fmt.Sprintf("客户端已连接: %s", r.RemoteAddr))

		conn.SetPingHandler(func(appData string) error {
			if s.showPingPong {
				s.emit("ping", "in", fmt.Sprintf("[%s] 收到 Ping%s", r.RemoteAddr, formatFrameData(appData)))
			}
			return conn.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(5*time.Second))
		})

		conn.SetPongHandler(func(appData string) error {
			if s.showPingPong {
				s.emit("pong", "in", fmt.Sprintf("[%s] 收到 Pong%s", r.RemoteAddr, formatFrameData(appData)))
			}
			return nil
		})

		defer func() {
			s.mu.Lock()
			delete(s.serverConns, conn)
			s.mu.Unlock()
			_ = conn.Close()
			s.emit("info", "system", fmt.Sprintf("客户端已断开: %s", r.RemoteAddr))
		}()

		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			s.emit("message", "in", string(msg))
		}
	})

	srv := &http.Server{Handler: mux}
	s.mu.Lock()
	s.mode = "server"
	s.server = srv
	s.showPingPong = showPingPong
	s.enableSlash = true
	s.mu.Unlock()

	s.emit("listening", "system", fmt.Sprintf("WebSocket 服务端已监听 ws://127.0.0.1:%d", port))

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			s.emit("error", "system", fmt.Sprintf("服务端异常退出: %v", err))
		}
	}()

	return nil
}

// SendMessage sends text or executes wscat slash commands (/ping, /pong, /close).
func (s *WebSocketService) SendMessage(text string) error {
	s.mu.Lock()
	mode := s.mode
	client := s.clientConn
	enableSlash := s.enableSlash
	conns := make([]*websocket.Conn, 0, len(s.serverConns))
	for c := range s.serverConns {
		conns = append(conns, c)
	}
	s.mu.Unlock()

	if mode == "" {
		return fmt.Errorf("当前未连接或未启动监听")
	}

	if enableSlash && strings.HasPrefix(text, "/") {
		return s.handleSlashCommand(text, mode, client, conns)
	}

	if mode == "client" {
		if client == nil {
			return fmt.Errorf("客户端连接已断开")
		}
		if err := client.WriteMessage(websocket.TextMessage, []byte(text)); err != nil {
			return fmt.Errorf("发送失败: %w", err)
		}
		s.emit("message", "out", text)
		return nil
	}

	if len(conns) == 0 {
		return fmt.Errorf("当前没有已连接的客户端")
	}
	for _, c := range conns {
		_ = c.WriteMessage(websocket.TextMessage, []byte(text))
	}
	s.emit("message", "out", text)
	return nil
}

func (s *WebSocketService) handleSlashCommand(raw string, mode string, client *websocket.Conn, conns []*websocket.Conn) error {
	parts := strings.SplitN(strings.TrimSpace(raw), " ", 2)
	cmd := strings.ToLower(parts[0])
	arg := ""
	if len(parts) > 1 {
		arg = parts[1]
	}

	targets := conns
	if mode == "client" && client != nil {
		targets = []*websocket.Conn{client}
	}

	switch cmd {
	case "/ping":
		for _, c := range targets {
			if err := c.WriteControl(websocket.PingMessage, []byte(arg), time.Now().Add(5*time.Second)); err != nil {
				return fmt.Errorf("发送 Ping 失败: %w", err)
			}
		}
		s.emit("ping", "out", fmt.Sprintf("发送 Ping 帧%s", formatFrameData(arg)))
		return nil
	case "/pong":
		for _, c := range targets {
			if err := c.WriteControl(websocket.PongMessage, []byte(arg), time.Now().Add(5*time.Second)); err != nil {
				return fmt.Errorf("发送 Pong 失败: %w", err)
			}
		}
		s.emit("pong", "out", fmt.Sprintf("发送 Pong 帧%s", formatFrameData(arg)))
		return nil
	case "/close":
		code := websocket.CloseNormalClosure
		reason := ""
		if arg != "" {
			sub := strings.SplitN(arg, ",", 2)
			if parsed, err := strconv.Atoi(strings.TrimSpace(sub[0])); err == nil {
				code = parsed
			}
			if len(sub) > 1 {
				reason = strings.TrimSpace(sub[1])
			}
		}
		payload := websocket.FormatCloseMessage(code, reason)
		for _, c := range targets {
			_ = c.WriteControl(websocket.CloseMessage, payload, time.Now().Add(3*time.Second))
		}
		return s.Disconnect()
	default:
		// Not a recognized slash command; send as normal text
		for _, c := range targets {
			if err := c.WriteMessage(websocket.TextMessage, []byte(raw)); err != nil {
				return fmt.Errorf("发送失败: %w", err)
			}
		}
		s.emit("message", "out", raw)
		return nil
	}
}

// Disconnect closes the active client connection or stops the local WebSocket server.
func (s *WebSocketService) Disconnect() error {
	s.mu.Lock()
	mode := s.mode
	client := s.clientConn
	srv := s.server
	conns := make([]*websocket.Conn, 0, len(s.serverConns))
	for c := range s.serverConns {
		conns = append(conns, c)
	}
	s.mode = ""
	s.clientConn = nil
	s.server = nil
	s.serverConns = make(map[*websocket.Conn]bool)
	s.mu.Unlock()

	if mode == "client" && client != nil {
		_ = client.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
			time.Now().Add(time.Second),
		)
		_ = client.Close()
	}

	if mode == "server" {
		for _, c := range conns {
			_ = c.Close()
		}
		if srv != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = srv.Shutdown(ctx)
			cancel()
		}
		s.emit("closed", "system", "WebSocket 服务端已停止")
	}

	return nil
}
