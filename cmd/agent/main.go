package main

import (
	"log"
	"os"
	"time"

	"github.com/screspod/wg-relay/internal/wg"
)

func main() {
	iface := os.Getenv("WG_IFACE")
	if iface == "" {
		iface = "wg0"
	}

	log.Printf("agent starting: iface=%s", iface)

	logStatus := func() {
		status, err := wg.PeerStatus(iface)
		if err != nil {
			log.Printf("peer status error: %v", err)
			return
		}
		log.Printf("peer handshake: %s", status)
	}

	logStatus()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		logStatus()
	}
}
