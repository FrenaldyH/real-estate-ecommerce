package main

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
)

// A request that is still running when the server is told to stop must get its answer.
func TestShutdownWaitsForOpenRequests(t *testing.T) {
	logger.Init()
	const addr = "127.0.0.1:18099"
	started := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/ready", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(300 * time.Millisecond)
		io.WriteString(w, "selesai")
	})
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, &http.Server{Addr: addr, Handler: mux}) }()
	for range 100 {
		if res, err := http.Get("http://" + addr + "/ready"); err == nil {
			res.Body.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	go func() { <-started; stop() }()
	res, err := http.Get("http://" + addr + "/slow")
	if err != nil {
		t.Fatal("the open request was cut off:", err)
	}
	defer res.Body.Close()
	if body, _ := io.ReadAll(res.Body); string(body) != "selesai" {
		t.Errorf("got %q", body)
	}
	if err := <-done; err != nil {
		t.Error("shutdown failed:", err)
	}
}
