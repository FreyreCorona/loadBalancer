package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

const (
	Attempts int = iota
	Retry
)

var serverPool ServerPool

func main() {
	servers := flag.String("backends", "", "Backend to be balanced")
	port := flag.Int("port", 3030, "Port to serve")

	flag.Parse()

	if len(*servers) == 0 {
		log.Fatal("Please provide at leats one Backend to work")
	}

	tokens := strings.SplitSeq(*servers, ",")
	for token := range tokens {
		serverURL, err := url.Parse(token)
		if err != nil {
			log.Fatal(err)
		}
		proxy := httputil.NewSingleHostReverseProxy(serverURL)
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
			log.Printf("[%s] %s\n", serverURL.Host, e.Error())
			retries := GetRetryFromContext(r)
			if retries < 3 {
				select {
				case <-time.After(10 * time.Millisecond):
					ctx := context.WithValue(r.Context(), Retry, retries+1)
					proxy.ServeHTTP(w, r.WithContext(ctx))
				}
				return
			}
			serverPool.MarkBackendStatus(serverURL, false)
			attempts := GetAttemptsFromContext(r)
			log.Printf("%s(%s) Attempting retry %d\n", r.RemoteAddr, r.URL.Path, attempts)
			ctx := context.WithValue(r.Context(), Attempts, attempts+1)
			loadBalance(w, r.WithContext(ctx))
		}

		serverPool.Add(&Backend{
			URL:          serverURL,
			Alive:        true,
			ReverseProxy: proxy,
		})
		log.Printf("Configured server: %s\n", serverURL)
	}
	server := http.Server{
		Addr:    fmt.Sprintf(":%d", *port),
		Handler: http.HandlerFunc(loadBalance),
	}
	go healthCheck()
	log.Printf("Load Balancer started at:%d\n", *port)
	log.Fatal(server.ListenAndServe())
}
