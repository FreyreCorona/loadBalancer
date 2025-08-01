package main

import (
	"log"
	"net/url"
	"sync"
	"sync/atomic"
)

type ServerPool struct {
	backends []*Backend
	current  uint64
}

func (s *ServerPool) Add(backend *Backend) {
	s.backends = append(s.backends, backend)
}

func (s *ServerPool) Next() int {
	return int(atomic.AddUint64(&s.current, uint64(1)) % uint64(len(s.backends)))
}

func (s *ServerPool) MarkBackendStatus(backendURL *url.URL, alive bool) {
	for _, b := range s.backends {
		if b.URL.String() == backendURL.String() {
			b.SetAlive(alive)
			break
		}
	}
}

func (s *ServerPool) GetNext() *Backend {
	var least *Backend
	min := int64(-1)

	for _, b := range s.backends {
		if !b.IsAlive() {
			continue
		}
		active := b.GetRequests()
		if least == nil || active < min {
			least = b
			min = active
		}
	}
	return least
}

func (s *ServerPool) HealthCheck() {
	var wg sync.WaitGroup

	for _, b := range s.backends {
		wg.Add(1)
		go func(backend *Backend) {
			defer wg.Done()
			status := "up"
			alive := isBackendAlive(b.URL)
			b.SetAlive(alive)
			if !alive {
				status = "down"
			}
			log.Printf("INFO:  %s  STATUS:%s\n", b.URL, status)
		}(b)
	}
	wg.Wait()
}
