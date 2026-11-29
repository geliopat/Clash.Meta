package http

import (
	"context"
	"errors"
	"testing"
	"strings"

	"github.com/metacubex/mihomo/listener/inner"
	"github.com/metacubex/http"
)

func TestRequiredTunnelDoesNotFallbackWhenUninitialized(t *testing.T) {
	previous := inner.GetTunnel()
	inner.New(nil)
	t.Cleanup(func() { inner.New(previous) })
	resp, err := HttpRequest(context.Background(), "http://127.0.0.1:1", http.MethodGet, nil, nil, WithRequiredTunnel())
	if resp != nil {
		resp.Body.Close()
		t.Fatal("request unexpectedly received a response")
	}
	if err == nil || !strings.Contains(err.Error(), "tunnel uninitialized") {
		t.Fatalf("required INNER request returned %v", err)
	}
}

func TestRoutedDownloadHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	conn, err := DialRoutedDownload(ctx, "tcp", "127.0.0.1:80", "")
	if conn != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled routed dial = %v, %v", conn, err)
	}
}
