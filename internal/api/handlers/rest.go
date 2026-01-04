// internal/betfair/rest/handlers.go

package handlers

import (
	betfair_rest "betfair-api-wrapper-go/internal/betfair/rest"
	"betfair-api-wrapper-go/internal/util"
	"encoding/json"
	"net/http"
)

type RestHandler struct {
	client *betfair_rest.RestClient
}

func NewRestHandler(client *betfair_rest.RestClient) *RestHandler {
	return &RestHandler{client: client}
}

// GET /api/rest/event-types
func (h *RestHandler) ListEventTypes(w http.ResponseWriter, r *http.Request) {
	result, err := h.client.ListEventTypes()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GET /api/rest/competitions?eventTypeIds=1,2&countryCodes=GB,AU
func (h *RestHandler) ListCompetitions(w http.ResponseWriter, r *http.Request) {
	eventTypeIds := util.ParseQueryArrayOrNil(r, "eventTypeIds")
	countryCodes := util.ParseQueryArrayOrNil(r, "countryCodes")

	result, err := h.client.ListCompetitions(eventTypeIds, countryCodes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GET /api/rest/countries
func (h *RestHandler) ListCountries(w http.ResponseWriter, r *http.Request) {
	result, err := h.client.ListCountries()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GET /api/rest/events?competitionIds=1,2&textQuery=match
func (h *RestHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	competitionIds := util.ParseQueryArrayOrNil(r, "competitionIds")
	textQuery := r.URL.Query().Get("textQuery") // empty string if not present

	result, err := h.client.ListEvents(competitionIds, textQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GET /api/rest/market-types?eventTypeIds=1,2&textQuery=match
func (h *RestHandler) ListMarketTypes(w http.ResponseWriter, r *http.Request) {
	eventTypeIds := util.ParseQueryArrayOrNil(r, "eventTypeIds")
	textQuery := r.URL.Query().Get("textQuery") // empty string if not present

	result, err := h.client.ListMarketTypes(eventTypeIds, textQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GET /api/rest/market-catalogues?eventIds=1,2&marketTypeIds=MATCH_ODDS
func (h *RestHandler) ListMarketCatalogues(w http.ResponseWriter, r *http.Request) {
	eventIds := util.ParseQueryArrayOrNil(r, "eventIds")
	marketTypeIds := util.ParseQueryArrayOrNil(r, "marketTypeIds")

	result, err := h.client.ListMarketCatalogues(eventIds, marketTypeIds)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GET /api/rest/market-selections?marketIds=1.123,1.456
func (h *RestHandler) ListMarketSelections(w http.ResponseWriter, r *http.Request) {
	marketIds := util.ParseQueryArrayOrNil(r, "marketIds")

	result, err := h.client.ListMarketSelections(marketIds)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GET /api/rest/market-book?marketIds=1.123,1.456
func (h *RestHandler) ListMarketBook(w http.ResponseWriter, r *http.Request) {
	marketIds := util.ParseQueryArrayOrNil(r, "marketIds")
	selectionIds := util.ParseQueryArrayOrNil(r, "selectionIds")

	result, err := h.client.ListMarketBook(marketIds, selectionIds)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
