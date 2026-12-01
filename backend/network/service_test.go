package network

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPingHostUTF8(t *testing.T) {
	svc := NewNetworkService()
	res, err := svc.PingHost("127.0.0.1", 1)
	if err != nil {
		t.Fatalf("PingHost failed: %v", err)
	}
	if !utf8.ValidString(res.Output) {
		t.Fatalf("PingHost output is not valid UTF-8: %q", res.Output)
	}
	if strings.ContainsRune(res.Output, '\uFFFD') {
		t.Fatalf("PingHost output contains replacement chars: %q", res.Output)
	}
}
