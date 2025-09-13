package server

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"monitor/pkg/models"
	"monitor/pkg/storage"
)

//go:embed static/*
//go:embed static/assets/*
var staticFiles embed.FS

type Server struct {
	store      storage.Store
	mux        *http.ServeMux
	clients    map[*Client]bool
	clientsMu  sync.RWMutex
	broadcast  chan *UpdateMessage
	register   chan *Client
	unregister chan *Client
	upgrader   websocket.Upgrader
}

type Client struct {
	conn   *websocket.Conn
	send   chan []byte
	server *Server
}

type UpdateMessage struct {
	Type    string      `json:"type"`
	Service string      `json:"service,omitempty"`
	Data    interface{} `json:"data"`
}

func New(store storage.Store) *Server {
	s := &Server{
		store:      store,
		mux:        http.NewServeMux(),
		clients:    make(map[*Client]bool),
		broadcast:  make(chan *UpdateMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for now
			},
		},
	}
	s.setupRoutes()
	go s.run()
	go s.monitorChanges()
	return s
}

func (s *Server) setupRoutes() {
	// API endpoints
	s.mux.HandleFunc("/api/services", s.handleServices)
	s.mux.HandleFunc("/api/latest", s.handleLatest)
	s.mux.HandleFunc("/api/history", s.handleHistory)
	s.mux.HandleFunc("/api/stats", s.handleStats)
	
	// WebSocket endpoint
	s.mux.HandleFunc("/ws", s.handleWebSocket)
	
	// Reverse proxy to LibreHardwareMonitor service
	// Allows dashboard to access sensors via same-origin at /lhm/* without CORS issues
	if proxy := newLHMProxy(); proxy != nil {
		s.mux.Handle("/lhm/", http.StripPrefix("/lhm", proxy))
	} else {
		log.Printf("LHM reverse proxy disabled: invalid LHM_URL")
	}
	
	// Static files - serve from the embedded static directory
	subFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Printf("Failed to create sub filesystem: %v", err)
		// Fallback to serving from root
		s.mux.Handle("/", http.FileServer(http.FS(staticFiles)))
	} else {
		s.mux.Handle("/", http.FileServer(http.FS(subFS)))
	}
}

// newLHMProxy creates a reverse proxy to the LibreHardwareMonitor service
// Target can be overridden via LHM_URL env var (default: http://localhost:8888)
func newLHMProxy() *httputil.ReverseProxy {
	target := os.Getenv("LHM_URL")
	if target == "" {
		target = "http://localhost:8888"
	}
	u, err := url.Parse(target)
	if err != nil {
		log.Printf("invalid LHM_URL %q: %v", target, err)
		return nil
	}
	proxy := httputil.NewSingleHostReverseProxy(u)
	// Propagate real client IP
	originalDirector := proxy.Director
	proxy.Director = func(r *http.Request) {
		originalDirector(r)
		r.Header.Set("X-Forwarded-Host", r.Host)
		r.Header.Set("X-Forwarded-Proto", "http")
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
		log.Printf("LHM proxy error: %v", e)
		http.Error(w, "LHM service unavailable", http.StatusBadGateway)
	}
	return proxy
}

func (s *Server) Start(addr string) error {
	log.Printf("Dashboard server starting on http://%s", addr)
	return http.ListenAndServe(addr, s.mux)
}

func (s *Server) handleServices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	services, err := s.store.GetServices(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services)
}

func (s *Server) handleLatest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	results, err := s.store.GetLatestResults(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	service := r.URL.Query().Get("service")
	hours := 24 // Default to 24 hours
	
	if h := r.URL.Query().Get("hours"); h != "" {
		fmt.Sscanf(h, "%d", &hours)
	}
	
	results, err := s.store.GetHistory(ctx, service, hours)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	stats, err := s.store.GetStats(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	
	client := &Client{
		conn:   conn,
		send:   make(chan []byte, 256),
		server: s,
	}
	
	s.register <- client
	
	go client.writePump()
	go client.readPump()
}

func (s *Server) run() {
	for {
		select {
		case client := <-s.register:
			s.clientsMu.Lock()
			s.clients[client] = true
			s.clientsMu.Unlock()
			log.Printf("Client connected. Total: %d", len(s.clients))
			
			// Send initial data
			s.sendInitialData(client)
			
		case client := <-s.unregister:
			s.clientsMu.Lock()
			if _, ok := s.clients[client]; ok {
				delete(s.clients, client)
				close(client.send)
				s.clientsMu.Unlock()
				log.Printf("Client disconnected. Total: %d", len(s.clients))
			} else {
				s.clientsMu.Unlock()
			}
			
		case message := <-s.broadcast:
			s.clientsMu.RLock()
			for client := range s.clients {
				select {
				case client.send <- s.marshalMessage(message):
				default:
					close(client.send)
					delete(s.clients, client)
				}
			}
			s.clientsMu.RUnlock()
		}
	}
}

func (s *Server) monitorChanges() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	var lastResults []models.CheckResult
	
	for {
		<-ticker.C
		
		ctx := context.Background()
		results, err := s.store.GetLatestResults(ctx)
		if err != nil {
			log.Printf("Error fetching results: %v", err)
			continue
		}
		
		// Check for changes
		for _, result := range results {
			changed := true
			for _, last := range lastResults {
				if result.Service == last.Service && result.State == last.State && result.TS == last.TS {
					changed = false
					break
				}
			}
			
			if changed {
				s.broadcast <- &UpdateMessage{
					Type:    "service_update",
					Service: result.Service,
					Data:    result,
				}
			}
		}
		
		// Also send stats update
		stats, _ := s.store.GetStats(ctx)
		s.broadcast <- &UpdateMessage{
			Type: "stats_update",
			Data: stats,
		}
		
		lastResults = results
	}
}

func (s *Server) sendInitialData(client *Client) {
	ctx := context.Background()
	
	// Send latest results
	results, err := s.store.GetLatestResults(ctx)
	if err == nil {
		msg := &UpdateMessage{
			Type: "initial_services",
			Data: results,
		}
		client.send <- s.marshalMessage(msg)
	}
	
	// Send stats
	stats, err := s.store.GetStats(ctx)
	if err == nil {
		msg := &UpdateMessage{
			Type: "initial_stats",
			Data: stats,
		}
		client.send <- s.marshalMessage(msg)
	}
}

func (s *Server) marshalMessage(msg *UpdateMessage) []byte {
	data, _ := json.Marshal(msg)
	return data
}

func (c *Client) readPump() {
	defer func() {
		c.server.unregister <- c
		c.conn.Close()
	}()
	
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	
	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			c.conn.WriteMessage(websocket.TextMessage, message)
			
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
