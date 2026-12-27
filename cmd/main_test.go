package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
)

// A request that is still running when the server is told to stop must get its answer.
func TestShutdownWaitsForOpenRequests(t *testing.T) {
	logger.Log = slog.New(slog.DiscardHandler)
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

func TestAskOwnerValidatesInput(t *testing.T) {
	const answers = "pemilik\nNama Pemilik\npemilik@example.com\n080000000009\n0000000000000009\n"
	ask := func(in string, passwords ...string) error {
		_, err := askOwner(strings.NewReader(in), io.Discard, func() (string, error) {
			p := passwords[0]
			passwords = passwords[1:]
			return p, nil
		})
		return err
	}
	if err := ask(answers, "rahasia-123", "rahasia-123"); err != nil {
		t.Error("valid input was refused:", err)
	}
	if ask(answers, "rahasia-123", "rahasia-124") == nil {
		t.Error("different passwords were accepted")
	}
	if ask(answers, "pendek", "pendek") == nil {
		t.Error("a short password was accepted")
	}
	if ask(strings.Replace(answers, "0000000000000009", "123", 1), "rahasia-123", "rahasia-123") == nil {
		t.Error("a short NIK was accepted")
	}
}
