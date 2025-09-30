

# MVP WebSockets (Go)

Minimal, production-minded example demonstrating how a Go server can push notifications to passive browser clients via WebSocket.

Overview
- Clients open `http://localhost:8080` and remain passive: they do not send messages. The page only displays whatever the server pushes.
- An admin/developer triggers messages by visiting a separate HTTP endpoint (for example `GET /kirim-notif?msg=hello`). The server immediately broadcasts the message to all connected clients.

Why this is useful
- Shows a simple server->client push pattern suitable for alerts, notifications, or lightweight status dashboards.
- Serves as a minimal, extensible base to add authentication, message formats, persistence, or scaling layers.

Key files
- `main.go` — WebSocket server using `github.com/gorilla/websocket`. Serves static client and exposes `/kirim-notif` admin endpoint.
- `static/index.html` — Passive client that connects to `/ws` and renders incoming messages.
- `go.mod` — module and dependency declarations.

Quick start

1) Build and run the server:

```bash
go run main.go
```

2) Open a passive client in a browser (tab A):

```
http://localhost:8080
```

3) Trigger a notification from another tab (tab B) or via curl:

```
http://localhost:8080/kirim-notif?msg=hello-from-admin

# or
curl "http://localhost:8080/kirim-notif?msg=hello-from-admin"
```

The message will appear in all connected passive clients.

Security & production notes
- The WebSocket upgrader currently allows all origins (CheckOrigin returns `true`). Restrict origins or validate headers before deploying to production.
- The admin endpoint is unauthenticated. Add authentication (API key, Basic Auth, or session) before exposing it publicly.
- Consider rate-limiting, batching, or message queues for high-volume use cases.

Optional enhancements
- Add a small admin UI to send messages from the browser.
- Switch to a JSON message schema (sender, timestamp, level) and render accordingly in the client.
- Protect `/kirim-notif` with token-based auth or Basic Auth.
- Add unit tests for the hub broadcast logic and graceful shutdown handling.

Next steps
Tell me which enhancement you'd like (admin UI, secured admin endpoint, JSON messages, tests) and I will implement it.
