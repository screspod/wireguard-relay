package main

import (
	"log"
	"net/http"
	"os"

	"github.com/screspod/wg-relay/internal/proxy"
)

func main() {
	target := os.Getenv("RELAY_TARGET")
	if target == "" {
		target = "http://10.0.0.2:8080"
	}
	addr := os.Getenv("RELAY_ADDR")
	if addr == "" {
		addr = ":9090"
	}

	log.Printf("relay starting: listen=%s target=%s", addr, target)

	handler := proxy.New(target)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("relay failed: %v", err)
	}
}
