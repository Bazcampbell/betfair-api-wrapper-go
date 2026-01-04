// internal/betfair/stream/stream.go

package betfair_stream

import "betfair-api-wrapper-go/internal/credentials"

type StreamClient struct {
	sessionToken string
}

func NewStreamClient(creds credentials.BetfairCredentials, sessionToken string) (*StreamClient, error) {
	return &StreamClient{
		sessionToken: sessionToken,
	}, nil
}
