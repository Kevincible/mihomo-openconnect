package route

import (
	"context"
	"testing"
	"time"

	"github.com/metacubex/http"
	"github.com/metacubex/http/httptest"
)

func TestIdleStreamsStopOnCancel(t *testing.T) {
	for path, handler := range map[string]http.HandlerFunc{
		"/logs": getLogs, "/traffic": traffic, "/memory": memory,
	} {
		t.Run(path, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
			done := make(chan struct{})
			go func() {
				defer close(done)
				handler(httptest.NewRecorder(), req)
			}()
			cancel()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("idle stream did not stop after cancellation")
			}
		})
	}
}
