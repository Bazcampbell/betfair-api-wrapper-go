// internal/betfair/rest/endpoints.go

package betfair_rest

import (
	"betfair-api-wrapper-go/internal/util"
	"fmt"
)

const BASE_URL = "https://api.betfair.com/exchange/betting/rest/v1.0/"

func (r *RestClient) ListEventTypes() ([]ListEventTypesResponse, error) {
	url := BASE_URL + "listEventTypes/"
	body := map[string]interface{}{"filter": map[string]interface{}{}}
	return util.GenericPost[[]ListEventTypesResponse](r.client, url, body, r.creds.AppKey, r.SessionToken)
}

func (r *RestClient) ListCompetitions(eventTypeIds []string, countryCodes []string) ([]ListCompetitionsResponse, error) {
	url := BASE_URL + "listCompetitions/"
	body := ListRequest{
		Filter: MarketFilter{
			EventTypeIds:    eventTypeIds,
			MarketCountries: countryCodes,
		},
	}

	return util.GenericPost[[]ListCompetitionsResponse](r.client, url, body, r.creds.AppKey, r.SessionToken)
}

func (r *RestClient) ListCountries() ([]ListCountriesResponse, error) {
	url := BASE_URL + "listCountries/"
	body := map[string]interface{}{"filter": map[string]interface{}{}}
	return util.GenericPost[[]ListCountriesResponse](r.client, url, body, r.creds.AppKey, r.SessionToken)
}

func (r *RestClient) ListEvents(compIdList []string, textQuery string) ([]ListEventsResponse, error) {
	url := BASE_URL + "listEvents/"
	body := ListRequest{
		Filter: MarketFilter{
			ComptetitionIds: compIdList,
			TextQuery:       textQuery,
		},
	}

	return util.GenericPost[[]ListEventsResponse](r.client, url, body, r.creds.AppKey, r.SessionToken)
}

func (r *RestClient) ListMarketTypes(eventTypeIds []string, textQuery string) ([]ListMarketTypesResponse, error) {
	url := BASE_URL + "listMarketTypes/"
	body := ListRequest{
		Filter: MarketFilter{
			EventTypeIds: eventTypeIds,
			TextQuery:    textQuery,
		},
	}

	return util.GenericPost[[]ListMarketTypesResponse](r.client, url, body, r.creds.AppKey, r.SessionToken)
}

func (r *RestClient) ListMarketCatalogues(eventIds, marketTypeIds []string) ([]ListMarketCataloguesResponse, error) {
	url := BASE_URL + "listMarketCatalogue/"
	body := ListRequest{
		Filter: MarketFilter{
			EventIds:        eventIds,
			MarketTypeCodes: marketTypeIds,
		},
		MaxResults:       1000,
		MarketProjection: []MarketProjection{MARKET_START_TIME},
	}

	return util.GenericPost[[]ListMarketCataloguesResponse](r.client, url, body, r.creds.AppKey, r.SessionToken)
}

func (r *RestClient) ListMarketSelections(marketIds []string) ([]ListMarketCataloguesResponse, error) {
	url := BASE_URL + "listMarketCatalogue/"
	body := ListRequest{
		Filter: MarketFilter{
			MarketIds: marketIds,
		},
		MaxResults:       1000,
		MarketProjection: []MarketProjection{RUNNER_DESCRIPTION},
	}

	return util.GenericPost[[]ListMarketCataloguesResponse](r.client, url, body, r.creds.AppKey, r.SessionToken)
}

func (r *RestClient) ListMarketBook(marketIds, selectionIds []string) ([]ListMarketBookResponse, error) {
	url := BASE_URL + "listMarketBook/"
	body := ListMarketBookRequest{
		MarketIds:    marketIds,
		SelectionIds: selectionIds,
		PriceProjection: PriceProjection{
			PriceData: []PriceData{EX_BEST_OFFERS},
			Overrides: ExBestOffersOverrides{
				BestPricesDepth: 3,
				RollupModel:     STAKE,
				RollupLimit:     100,
			},
			Virtualise: false,
		},
		OrderProjection: EXECUTION_COMPLETE,
	}

	result, err := util.GenericPost[[]ListMarketBookResponse](r.client, url, body, r.creds.AppKey, r.SessionToken)
	if err != nil {
		return nil, err
	}

	// Filter runners to only include requested selectionIds
	if len(selectionIds) > 0 {
		selectionSet := make(map[string]bool)
		for _, id := range selectionIds {
			selectionSet[id] = true
		}

		for i := range result {
			var filteredRunners []Runner
			for _, runner := range result[i].Runners {
				if selectionSet[fmt.Sprintf("%d", runner.SelectionId)] {
					filteredRunners = append(filteredRunners, runner)
				}
			}
			result[i].Runners = filteredRunners
		}
	}

	return result, nil
}
