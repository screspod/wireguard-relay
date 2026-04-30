#!/usr/bin/env bash
# Generates WireGuard keypairs and writes real keys into the .conf files.
# Run once before docker-compose up. Output files are gitignored.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

relay_priv=$(wg genkey)
relay_pub=$(echo "$relay_priv" | wg pubkey)
agent_priv=$(wg genkey)
agent_pub=$(echo "$agent_priv" | wg pubkey)

cat > "$SCRIPT_DIR/wg0-relay.conf" <<EOF
[Interface]
PrivateKey = $relay_priv
Address = 10.0.0.1/24
ListenPort = 51820

[Peer]
PublicKey = $agent_pub
AllowedIPs = 10.0.0.2/32
EOF

cat > "$SCRIPT_DIR/wg0-agent.conf" <<EOF
[Interface]
PrivateKey = $agent_priv
Address = 10.0.0.2/24

[Peer]
PublicKey = $relay_pub
Endpoint = <relay-host>:51820
AllowedIPs = 10.0.0.1/32
PersistentKeepalive = 25
EOF

echo "Keys written to config/wg0-relay.conf and config/wg0-agent.conf"
echo "Edit config/wg0-agent.conf and replace <relay-host> with your relay's public IP or hostname."
