package main

import (
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
)

type Backend struct {
	URL            *url.URL
	Alive          bool
	mux            sync.RWMutex
	ReverseProxy   *httputil.ReverseProxy
	ActiveRequests int64
}

func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	b.Alive = alive
	b.mux.Unlock()
}

func (b *Backend) IsAlive() bool {
	b.mux.RLock()
	alive := b.Alive
	b.mux.RUnlock()
	return alive
}

func (b *Backend) GetRequests() int64 {
	return atomic.LoadInt64(&b.ActiveRequests)
}

func (b *Backend) UpdateRequests(delta int64) {
	atomic.AddInt64(&b.ActiveRequests, delta)
}
