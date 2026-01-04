// internal/api/api.go

package api

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"

	"betfair-api-wrapper-go/internal/api/handlers"
	betfair_rest "betfair-api-wrapper-go/internal/betfair/rest"
	betfair_stream "betfair-api-wrapper-go/internal/betfair/stream"
)

type APIServer struct {
	port         string
	apiKey       string
	restClient   *betfair_rest.RestClient
	streamClient *betfair_stream.StreamClient

	restHandler   *handlers.RestHandler
	streamHandler *handlers.StreamHandler
}

func NewAPIServer(port, apiKey string, restClient *betfair_rest.RestClient, streamClient *betfair_stream.StreamClient) *APIServer {
	return &APIServer{
		port:         port,
		apiKey:       apiKey,
		restClient:   restClient,
		streamClient: streamClient,
	}
}

// Router returns the fully configured http.Handler
func (s *APIServer) Router() http.Handler {
	r := mux.NewRouter()

	// Global CORS middleware
	r.Use(s.CorsMiddlewareMux())
	r.Use(s.AuthMiddlewareMux())

	if s.restHandler == nil {
		s.restHandler = handlers.NewRestHandler(s.restClient)
	}
	if s.streamHandler == nil {
		s.streamHandler = handlers.NewStreamHandler(s.streamClient)
	}

	// REST endpoints
	r.HandleFunc("/api/rest/event-types", s.restHandler.ListEventTypes)
	r.HandleFunc("/api/rest/competitions", s.restHandler.ListCompetitions)
	r.HandleFunc("/api/rest/countries", s.restHandler.ListCountries)
	r.HandleFunc("/api/rest/events", s.restHandler.ListEvents)
	r.HandleFunc("/api/rest/market-types", s.restHandler.ListMarketTypes)
	r.HandleFunc("/api/rest/market-catalogues", s.restHandler.ListMarketCatalogues)
	r.HandleFunc("/api/rest/market-selections", s.restHandler.ListMarketSelections)
	r.HandleFunc("/api/rest/market-book", s.restHandler.ListMarketBook)

	return r
}

// Start the server (blocking call)
func (s *APIServer) Start() error {
	slog.Info("server starting", "port", s.port)
	return http.ListenAndServe(":"+s.port, s.Router())
}
