package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type browserSessions struct {
	mu       sync.Mutex
	open     int
	idle     *time.Timer
	grace    time.Duration
	done     <-chan struct{}
	shutdown func()
}

func (s *browserSessions) waitForFirstTab(timeout time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open == 0 {
		s.scheduleShutdown(timeout)
	}
}

func (s *browserSessions) watch(w http.ResponseWriter, r *http.Request) {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	s.mu.Lock()
	select {
	case <-s.done:
		s.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	default:
	}
	if s.idle != nil {
		s.idle.Stop()
		s.idle = nil
	}
	s.open++
	s.mu.Unlock()
	defer s.tabClosed()

	w.Header().Set("Content-Type", "text/event-stream")
	if _, err := fmt.Fprint(w, "retry: 750\n: connected\n\n"); err != nil {
		return
	}
	if err := http.NewResponseController(w).Flush(); err != nil {
		return
	}
	select {
	case <-r.Context().Done():
	case <-s.done:
	}
}

func (s *browserSessions) tabClosed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open--
	if s.open == 0 {
		select {
		case <-s.done:
			return
		default:
			s.scheduleShutdown(s.grace)
		}
	}
}

// The grace period gives a reloading tab time to replace its old connection.
// The caller holds mu so a replaced timer cannot close a newly connected tab.
func (s *browserSessions) scheduleShutdown(delay time.Duration) {
	if s.idle != nil {
		s.idle.Stop()
	}
	var timer *time.Timer
	timer = time.AfterFunc(delay, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.idle == timer {
			s.idle = nil
			s.shutdown()
		}
	})
	s.idle = timer
}
