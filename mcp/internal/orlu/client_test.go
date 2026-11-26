package orlu

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// orlu가 멈추면 도구 호출도 같이 멈춘다. 정해진 시간 안에 오류로 끝나야 한다.
func TestClientTimesOut(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-block }))
	defer srv.Close()
	defer close(block)
	old := requestTimeout
	requestTimeout = 50 * time.Millisecond
	defer func() { requestTimeout = old }()

	start := time.Now()
	_, _, err := NewClient(srv.URL, "tok").GetMe(context.Background(), "")
	if err == nil || time.Since(start) > 2*time.Second {
		t.Fatalf("err=%v after %v", err, time.Since(start))
	}
}
