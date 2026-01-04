// internal/api/handlers/stream_handler.go
package handlers

import (
	betfair_stream "betfair-api-wrapper-go/internal/betfair/stream"
	"fmt"
	"net/http"
	"time"
)

type StreamHandler struct {
	client *betfair_stream.StreamClient
}

func NewStreamHandler(client *betfair_stream.StreamClient) *StreamHandler {
	return &StreamHandler{client: client}
}

// GET /api/stream
// Server-Sent Events (SSE) – most common and simple for Betfair stream
func (h *StreamHandler) ServeSSE(w http.ResponseWriter, r *http.Request) {
	// Set proper SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Optional: allow CORS if frontend is on different domain
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// In real implementation you would:
	// 1. Authenticate user/session if needed
	// 2. Subscribe to desired markets/orders
	// 3. Forward messages from stream client

	// Example dummy implementation
	fmt.Fprintf(w, "event: connected\ndata: Stream connected at %s\n\n", time.Now().Format(time.RFC3339))
	flusher.Flush()

	// Real case: use channel from stream client
	// for msg := range h.client.Messages() { ... }

	// Keep connection alive with heartbeat
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			// Client disconnected
			return

		case <-ticker.C:
			fmt.Fprintf(w, "event: heartbeat\ndata: alive\n\n")
			flusher.Flush()

			// Real case would have:
			// case update := <-h.client.MarketUpdates():
			//     fmt.Fprintf(w, "data: %s\n\n", update.JSON())
			//     flusher.Flush()
		}
	}
}
