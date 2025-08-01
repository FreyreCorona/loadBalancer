package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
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
		proxy.ErrorHandler = NewErrorHandler(proxy, serverURL)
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
