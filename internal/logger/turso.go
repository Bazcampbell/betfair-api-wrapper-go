// app/tursoLogger/logger.go
package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	once      sync.Once
	url       string
	authToken string
	client    = &http.Client{}
)

// Init should be called exactly once from main (after loading .env)
func Init(tursoURL, tursoAuthToken string) error {
	once.Do(func() {
		if tursoURL == "" || tursoAuthToken == "" {
			panic("Turso URL and AuthToken must be provided") // or return error — panic is fine for startup
		}

		// Convert libsql:// → https:// for HTTP API
		if strings.HasPrefix(tursoURL, "libsql://") {
			tursoURL = strings.Replace(tursoURL, "libsql://", "https://", 1)
		}

		url = tursoURL
		authToken = tursoAuthToken
	})

	return nil
}

// LogToTurso — call this from anywhere, anytime
func LogToTurso(level LogLevel, message string) error {
	if url == "" || authToken == "" {
		return fmt.Errorf("logger not initialized - call logger.Init() in main")
	}

	switch level {
	case LogLevelError:
		slog.Error(message)
	case LogLevelWarning:
		slog.Warn(message)
	default:
		slog.Info(message)
	}

	location, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		return err
	}
	timestamp := time.Now().In(location).Format("02/01/2006 15:04:05")

	statements := []Statement{
		{
			Q:      "INSERT INTO logs (timestamp, application, level, message) VALUES (?, ?, ?, ?)",
			Params: []interface{}{timestamp, "betfair_api_wrapper", level, message},
		},
	}

	requestBody := TursoRequest{Statements: statements}
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+authToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var body bytes.Buffer
		body.ReadFrom(resp.Body)
		return fmt.Errorf("turso returned %d: %s", resp.StatusCode, body.String())
	}

	return nil
}
