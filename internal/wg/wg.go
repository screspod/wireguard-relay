package wg

import (
	"fmt"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl"
)

// PeerStatus opens the WireGuard interface and returns the last handshake
// time of the first peer as a formatted string.
func PeerStatus(iface string) (string, error) {
	c, err := wgctrl.New()
	if err != nil {
		return "", fmt.Errorf("wgctrl.New: %w", err)
	}
	defer c.Close()

	dev, err := c.Device(iface)
	if err != nil {
		return "", fmt.Errorf("device %q: %w", iface, err)
	}
	if len(dev.Peers) == 0 {
		return "no peers configured", nil
	}
	t := dev.Peers[0].LastHandshakeTime
	if t.IsZero() {
		return "no handshake yet", nil
	}
	return t.Format(time.RFC3339), nil
}
