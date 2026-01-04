// cmd/server/main.go

package main

import (
	"betfair-api-wrapper-go/internal/api"
	betfair_rest "betfair-api-wrapper-go/internal/betfair/rest"
	betfair_stream "betfair-api-wrapper-go/internal/betfair/stream"
	"betfair-api-wrapper-go/internal/credentials"
	"betfair-api-wrapper-go/internal/logger"
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	dbUrl := os.Getenv("TURSO_URL")
	dbKey := os.Getenv("TURSO_KEY")

	if dbUrl == "" || dbKey == "" {
		slog.Error("DB_URL or DB_KEY not set.")
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		slog.Error("PORT not set.")
		return
	}

	apiKey := os.Getenv("API_KEY")
	if port == "" {
		slog.Error("API_KEY not set.")
		return
	}

	err := logger.Init(dbUrl, dbKey)
	if err != nil {
		slog.Error("unable to initialise DB logger", "error", err)
		return
	}

	creds, err := credentials.LoadFromEnv()
	if err != nil {
		logger.LogToTurso(logger.LogLevelError, fmt.Sprintf("unable to load bf creds: %s", err.Error()))
		return
	}

	restClient, err := betfair_rest.NewRestClient(*creds)
	if err != nil {
		logger.LogToTurso(logger.LogLevelError, fmt.Sprintf("unable to init rest client: %s", err.Error()))
		return
	}

	streamClient, err := betfair_stream.NewStreamClient(*creds, restClient.SessionToken)
	if err != nil {
		logger.LogToTurso(logger.LogLevelError, fmt.Sprintf("unable to init stream client: %s", err.Error()))
		return
	}

	apiServer := api.NewAPIServer(port, apiKey, restClient, streamClient)

	apiServer.Start()
}
