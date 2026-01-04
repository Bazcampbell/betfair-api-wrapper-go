// internal/util/http.go

package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GenericPost[T any](client *http.Client, url string, body any, appKey, sessionToken string) (T, error) {
	var result T

	reqBody, err := json.Marshal(body)
	if err != nil {
		return result, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(reqBody))
	if err != nil {
		return result, err
	}

	req.Header.Set("X-Application", appKey)
	req.Header.Set("X-Authentication", sessionToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("http %d: %s", resp.StatusCode, string(bodyBytes))
	}

	if err = json.Unmarshal(bodyBytes, &result); err != nil {
		return result, err
	}

	return result, nil
}

// Helper function to parse comma-separated query params into string slice
// Returns nil if parameter is not present or empty
func ParseQueryArrayOrNil(r *http.Request, param string) []string {
	value := r.URL.Query().Get(param)
	if value == "" {
		return nil
	}

	// Split by comma
	var result []string
	for _, v := range SplitByComma(value) {
		if v != "" {
			result = append(result, v)
		}
	}

	// Return nil if no valid values found
	if len(result) == 0 {
		return nil
	}

	return result
}

func SplitByComma(s string) []string {
	var result []string
	current := ""
	for _, c := range s {
		if c == ',' {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}
