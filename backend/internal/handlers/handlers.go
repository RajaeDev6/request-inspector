package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/RajaeDev6/request-inspector/internal/config"
	"github.com/RajaeDev6/request-inspector/internal/database"
	"github.com/RajaeDev6/request-inspector/internal/websocket"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"golang.org/x/time/rate"
)

type Handlers struct {
	db  *database.DB
	hub *websocket.Hub
	cfg *config.Config
	// Rate limiter per endpoint
	limiters map[string]*rate.Limiter
}

func New(db *database.DB, hub *websocket.Hub) *Handlers {
	return &Handlers{
		db:       db,
		hub:      hub,
		cfg:      config.Load(),
		limiters: make(map[string]*rate.Limiter),
	}
}

func (h *Handlers) getLimiter(endpointID string) *rate.Limiter {
	if limiter, exists := h.limiters[endpointID]; exists {
		return limiter
	}
	// 100 requests per minute per endpoint
	limiter := rate.NewLimiter(rate.Every(time.Minute/100), 100)
	h.limiters[endpointID] = limiter
	return limiter
}

// CaptureRequest handles incoming requests to /i/{endpoint_id}
func (h *Handlers) CaptureRequest(w http.ResponseWriter, r *http.Request) {
	endpointID := chi.URLParam(r, "endpoint_id")
	if endpointID == "" {
		http.Error(w, "Invalid endpoint", http.StatusBadRequest)
		return
	}

	// Check if endpoint exists
	endpoint, err := h.db.GetEndpoint(endpointID)
	if err != nil {
		log.Printf("Error getting endpoint: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if endpoint == nil {
		http.Error(w, "Endpoint not found", http.StatusNotFound)
		return
	}

	// Rate limiting
	limiter := h.getLimiter(endpointID)
	if !limiter.Allow() {
		http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		return
	}

	// Read body with size limit
	r.Body = http.MaxBytesReader(w, r.Body, h.cfg.MaxBodySize)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if err.Error() == "http: request body too large" {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		log.Printf("Error reading body: %v", err)
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	// Capture headers
	headers := make(map[string]string)
	for key, values := range r.Header {
		headers[key] = strings.Join(values, ", ")
	}

	// Capture query params
	queryParams := make(map[string]string)
	for key, values := range r.URL.Query() {
		queryParams[key] = strings.Join(values, ", ")
	}

	// Get remote IP
	remoteIP := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		remoteIP = strings.Split(forwarded, ",")[0]
	} else if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		remoteIP = realIP
	}

	// Encode body as base64
	var bodyBase64 *string
	if len(body) > 0 {
		encoded := base64.StdEncoding.EncodeToString(body)
		bodyBase64 = &encoded
	}

	// Save request
	req := &database.Request{
		EndpointID:  endpointID,
		Method:      r.Method,
		Headers:     headers,
		BodyBase64:  bodyBase64,
		QueryParams: queryParams,
		RemoteIP:    remoteIP,
	}

	if err := h.db.SaveRequest(req); err != nil {
		log.Printf("Error saving request: %v", err)
		http.Error(w, "Error saving request", http.StatusInternalServerError)
		return
	}

	// Broadcast to WebSocket clients
	h.hub.BroadcastToEndpoint(endpointID, req)

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "captured",
		"message": "Request captured successfully",
	})
}

// CreateEndpoint creates a new endpoint
func (h *Handlers) CreateEndpoint(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ExpiresInHours *int `json:"expires_in_hours,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Generate unique endpoint ID
	endpointID := strings.ReplaceAll(uuid.New().String(), "-", "")[:16]

	var expiresAt *time.Time
	if req.ExpiresInHours != nil && *req.ExpiresInHours > 0 {
		exp := time.Now().Add(time.Duration(*req.ExpiresInHours) * time.Hour)
		expiresAt = &exp
	}

	endpoint, err := h.db.CreateEndpoint(endpointID, expiresAt)
	if err != nil {
		log.Printf("Error creating endpoint: %v", err)
		http.Error(w, "Error creating endpoint", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          endpoint.ID,
		"endpoint_id": endpoint.EndpointID,
		"url":         fmt.Sprintf("/i/%s", endpoint.EndpointID),
		"created_at":  endpoint.CreatedAt,
		"expires_at":  endpoint.ExpiresAt,
	})
}

// GetRequests retrieves requests for an endpoint
func (h *Handlers) GetRequests(w http.ResponseWriter, r *http.Request) {
	endpointID := chi.URLParam(r, "id")
	if endpointID == "" {
		http.Error(w, "Invalid endpoint ID", http.StatusBadRequest)
		return
	}

	limit := 100
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := fmt.Sscanf(limitStr, "%d", &limit); err != nil || parsed != 1 {
			limit = 100
		}
	}

	requests, err := h.db.GetRequests(endpointID, limit)
	if err != nil {
		log.Printf("Error getting requests: %v", err)
		http.Error(w, "Error getting requests", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"requests": requests,
		"count":    len(requests),
	})
}

// ReplayRequest replays a captured request
func (h *Handlers) ReplayRequest(w http.ResponseWriter, r *http.Request) {
	requestID := chi.URLParam(r, "request_id")
	if requestID == "" {
		http.Error(w, "Invalid request ID", http.StatusBadRequest)
		return
	}

	var replayReq struct {
		TargetURL string            `json:"target_url"`
		Headers   map[string]string `json:"headers,omitempty"`
		Body      *string           `json:"body,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&replayReq); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if replayReq.TargetURL == "" {
		http.Error(w, "target_url is required", http.StatusBadRequest)
		return
	}

	// Validate URL
	targetURL, err := url.Parse(replayReq.TargetURL)
	if err != nil {
		http.Error(w, "Invalid target URL", http.StatusBadRequest)
		return
	}

	// Get original request
	originalReq, err := h.db.GetRequestByID(requestID)
	if err != nil {
		log.Printf("Error getting request: %v", err)
		http.Error(w, "Error getting request", http.StatusInternalServerError)
		return
	}
	if originalReq == nil {
		http.Error(w, "Request not found", http.StatusNotFound)
		return
	}

	// Prepare replay request
	var body io.Reader
	if replayReq.Body != nil {
		body = strings.NewReader(*replayReq.Body)
	} else if originalReq.BodyBase64 != nil {
		decoded, err := base64.StdEncoding.DecodeString(*originalReq.BodyBase64)
		if err != nil {
			http.Error(w, "Error decoding body", http.StatusInternalServerError)
			return
		}
		body = strings.NewReader(string(decoded))
	}

	// Create HTTP request
	httpReq, err := http.NewRequest(originalReq.Method, targetURL.String(), body)
	if err != nil {
		http.Error(w, "Error creating request", http.StatusInternalServerError)
		return
	}

	// Set headers - use provided headers or original headers
	headers := originalReq.Headers
	if replayReq.Headers != nil {
		headers = replayReq.Headers
	}
	for key, value := range headers {
		httpReq.Header.Set(key, value)
	}

	// Execute request with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "Error reading response",
		})
		return
	}

	// Capture response headers
	respHeaders := make(map[string]string)
	for key, values := range resp.Header {
		respHeaders[key] = strings.Join(values, ", ")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"status_code": resp.StatusCode,
		"headers":     respHeaders,
		"body":        string(respBody),
		"body_base64": base64.StdEncoding.EncodeToString(respBody),
	})
}

// HandleWebSocket handles WebSocket connections
func (h *Handlers) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	endpointID := chi.URLParam(r, "endpoint_id")
	if endpointID == "" {
		http.Error(w, "Invalid endpoint ID", http.StatusBadRequest)
		return
	}

	// Verify endpoint exists
	endpoint, err := h.db.GetEndpoint(endpointID)
	if err != nil || endpoint == nil {
		http.Error(w, "Endpoint not found", http.StatusNotFound)
		return
	}

	conn, err := websocket.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := websocket.NewClient(h.hub, conn, endpointID)
	h.hub.Register(client)

	go client.WritePump()
	go client.ReadPump()
}
