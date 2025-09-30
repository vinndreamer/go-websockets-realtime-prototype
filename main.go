package main

import (
    "flag"
    "log"
    "net/http"
    "sync"

    "github.com/gorilla/websocket"
)

var addr = flag.String("addr", ":8080", "http service address")

// Simple hub that broadcasts messages to all connected clients.
type Hub struct {
    mu      sync.Mutex
    clients map[*websocket.Conn]bool
}

func NewHub() *Hub {
    return &Hub{clients: make(map[*websocket.Conn]bool)}
}

func (h *Hub) Add(c *websocket.Conn) {
    h.mu.Lock()
    defer h.mu.Unlock()
    h.clients[c] = true
}

func (h *Hub) Remove(c *websocket.Conn) {
    h.mu.Lock()
    defer h.mu.Unlock()
    delete(h.clients, c)
    c.Close()
}

func (h *Hub) Broadcast(sender *websocket.Conn, msgType int, msg []byte) {
    h.mu.Lock()
    defer h.mu.Unlock()
    for c := range h.clients {
        if c == sender {
            continue
        }
        // Best-effort write; drop client on error
        if err := c.WriteMessage(msgType, msg); err != nil {
            log.Printf("write error: %v", err)
            _ = c.Close()
            delete(h.clients, c)
        }
    }
}

// BroadcastAll sends the message to all connected clients (used by admin HTTP trigger).
func (h *Hub) BroadcastAll(msgType int, msg []byte) {
    h.mu.Lock()
    defer h.mu.Unlock()
    for c := range h.clients {
        if err := c.WriteMessage(msgType, msg); err != nil {
            log.Printf("write error: %v", err)
            _ = c.Close()
            delete(h.clients, c)
        }
    }
}

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true
    },
}

func serveWs(h *Hub, w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("upgrade: %v", err)
        return
    }
    h.Add(conn)
    defer h.Remove(conn)

    for {
        msgType, msg, err := conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                log.Printf("read error: %v", err)
            }
            break
        }
        // Echo back to others
        h.Broadcast(conn, msgType, msg)
    }
}

func main() {
    flag.Parse()
    hub := NewHub()

    fs := http.FileServer(http.Dir("./static"))
    http.Handle("/", fs)
    http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
        serveWs(hub, w, r)
    })

    // Admin trigger endpoint: visit /kirim-notif?msg=hello to broadcast to all passive clients.
    http.HandleFunc("/kirim-notif", func(w http.ResponseWriter, r *http.Request) {
        msg := r.URL.Query().Get("msg")
        if msg == "" {
            msg = "notif: server triggered"
        }
        hub.BroadcastAll(websocket.TextMessage, []byte(msg))
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte("ok"))
    })

    log.Printf("server listening on %s", *addr)
    if err := http.ListenAndServe(*addr, nil); err != nil {
        log.Fatalf("ListenAndServe: %v", err)
    }
}
