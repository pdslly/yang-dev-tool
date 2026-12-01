package network

import (
	"testing"
	"time"
)

func TestWebSocketClientAndServer(t *testing.T) {
	srv := NewWebSocketService()
	if err := srv.Listen(18923, true); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer srv.Disconnect()

	cli := NewWebSocketService()
	err := cli.Connect(WSConnectOptions{
		URL:          "ws://127.0.0.1:18923",
		ShowPingPong: true,
		EnableSlash:  true,
	})
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer cli.Disconnect()

	if err := cli.SendMessage("hello wscat"); err != nil {
		t.Fatalf("SendMessage failed: %v", err)
	}
	if err := cli.SendMessage("/ping test"); err != nil {
		t.Fatalf("SendMessage /ping failed: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	if err := cli.SendMessage("/close 1000, done"); err != nil {
		t.Fatalf("SendMessage /close failed: %v", err)
	}
}
