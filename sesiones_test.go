package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type sessionRecorder struct {
	*httptest.ResponseRecorder
	ready chan struct{}
}

func (w sessionRecorder) Flush() {
	w.ResponseRecorder.Flush()
	close(w.ready)
}

func connectTestTab(t *testing.T, sessions *browserSessions) (context.CancelFunc, <-chan struct{}) {
	t.Helper()
	ctx, closeTab := context.WithCancel(context.Background())
	t.Cleanup(closeTab)
	writer := sessionRecorder{httptest.NewRecorder(), make(chan struct{})}
	request := httptest.NewRequest(http.MethodGet, "/api/sesion", nil).WithContext(ctx)
	finished := make(chan struct{})
	go func() {
		sessions.watch(writer, request)
		close(finished)
	}()
	awaitSessionEvent(t, writer.ready, "the browser connection never opened")
	return closeTab, finished
}

func awaitSessionEvent(t *testing.T, event <-chan struct{}, failure string) {
	t.Helper()
	select {
	case <-event:
	case <-time.After(2 * time.Second):
		t.Fatal(failure)
	}
}

func TestBrowserSessionsKeepRunningUntilLastTabCloses(t *testing.T) {
	ctx, shutdown := context.WithCancel(context.Background())
	defer shutdown()
	sessions := browserSessions{grace: 120 * time.Millisecond, done: ctx.Done(), shutdown: shutdown}
	first, firstFinished := connectTestTab(t, &sessions)
	second, secondFinished := connectTestTab(t, &sessions)

	first()
	awaitSessionEvent(t, firstFinished, "the first tab did not disconnect")
	select {
	case <-ctx.Done():
		t.Fatal("closing one tab stopped File Storage while a second tab was open")
	case <-time.After(2 * sessions.grace):
	}

	second()
	awaitSessionEvent(t, secondFinished, "the second tab did not disconnect")
	reloaded, reloadedFinished := connectTestTab(t, &sessions)
	select {
	case <-ctx.Done():
		t.Fatal("reloading a tab stopped File Storage")
	case <-time.After(2 * sessions.grace):
	}

	reloaded()
	awaitSessionEvent(t, reloadedFinished, "the last tab did not disconnect")
	awaitSessionEvent(t, ctx.Done(), "closing the last tab did not stop File Storage")
}

func TestBrowserSessionsReleaseConnectionsOnExplicitQuit(t *testing.T) {
	ctx, shutdown := context.WithCancel(context.Background())
	defer shutdown()
	sessions := browserSessions{grace: 120 * time.Millisecond, done: ctx.Done(), shutdown: shutdown}
	_, disconnected := connectTestTab(t, &sessions)

	shutdown()
	awaitSessionEvent(t, disconnected, "the open tab held the server after quitting")
}
