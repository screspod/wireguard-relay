# wg-relay

A proof-of-concept WireGuard reverse proxy. A cloud relay forwards HTTP traffic to an on-site API over a WireGuard tunnel. The two sides share no network except the tunnel.

## Architecture

```
Internet → :9090 (cloud relay) ──WireGuard tunnel──▶ 10.0.0.2:8080 (on-site API)
```

- `cloud-net` and `onsite-net` are isolated Docker bridge networks
- No container is attached to both — the tunnel is the only path
- Breaking the tunnel makes `curl localhost:9090/hello` fail, which validates the setup is realistic

## Running

```sh
# Fill in real keys before running
make docker-up
curl localhost:9090/hello   # should return {"source":"on-site","status":"ok"}
```

If the WireGuard tunnel is down, the curl above will fail with a connection error. That's intentional — it proves traffic is actually routing through the tunnel and not via a shared Docker network.

## Config

Keys must be injected before use. The `.conf` files under `config/` are gitignored. Generate keys with:

```sh
wg genkey | tee relay.key | wg pubkey > relay.pub
wg genkey | tee agent.key | wg pubkey > agent.pub
```

Then fill in `config/wg0-relay.conf` and `config/wg0-agent.conf`.
