// internal/betfair/rest/rest.go

package betfair_rest

import (
	"betfair-api-wrapper-go/internal/credentials"
	"betfair-api-wrapper-go/internal/logger"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type RestClient struct {
	client       *http.Client
	SessionToken string
	creds        credentials.BetfairCredentials
	ctx          context.Context
	cancel       context.CancelFunc
}

func NewRestClient(creds credentials.BetfairCredentials) (*RestClient, error) {
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{creds.Certificate},
	}

	ctx, cancel := context.WithCancel(context.Background())
	r := &RestClient{
		creds: creds,
		client: &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
			},
			Timeout: 10 * time.Second,
		},
		ctx:    ctx,
		cancel: cancel,
	}

	// Keep alive every hours
	r.keepAliveTicker()

	return r, r.login()
}

func (r *RestClient) keepAliveTicker() {
	ticker := time.NewTicker(6 * time.Hour)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if err := r.keepAlive(); err != nil {
					logger.LogToTurso(logger.LogLevelError, fmt.Sprintf("unable to keep rest client alive: %s", err.Error()))
				}
			case <-r.ctx.Done():
				if err := r.logout(); err != nil {
					logger.LogToTurso(logger.LogLevelError, fmt.Sprintf("unable to logout of rest client: %s", err.Error()))
				}
				return
			}
		}
	}()
}

func (r *RestClient) login() error {
	loginUrl := "https://identitysso-cert.betfair.com.au/api/certlogin"

	params := url.Values{}
	params.Add("username", r.creds.Username)
	params.Add("password", r.creds.Password)
	paramsEncoded := params.Encode()

	req, err := http.NewRequest("POST", loginUrl, bytes.NewBufferString(paramsEncoded))
	if err != nil {
		return fmt.Errorf("unable to build request: %w", err)
	}

	req.Header.Set("X-Application", r.creds.AppKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("unable to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("unable to read response body: %w", err)
	}

	var loginResp LoginResponse
	err = json.Unmarshal(body, &loginResp)
	if err != nil {
		return fmt.Errorf("unable to parse response: %w", err)
	}

	if loginResp.Status == "SUCCESS" && len(loginResp.SessionToken) == 44 {
		r.SessionToken = loginResp.SessionToken
		return nil
	}

	return fmt.Errorf("malformed response: %s, token: %s", loginResp.Status, loginResp.SessionToken)
}

func (r *RestClient) keepAlive() error {
	keepAliveUrl := "https://identitysso.betfair.com.au/api/keepAlive"

	req, err := http.NewRequest("POST", keepAliveUrl, nil)
	if err != nil {
		return fmt.Errorf("unable to build request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Application", r.creds.AppKey)
	req.Header.Set("X-Authentication", r.SessionToken)

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("unable to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("unable to read response body: %w", err)
	}

	var keepAliveResponse KeepAliveResponse
	err = json.Unmarshal(body, &keepAliveResponse)
	if err != nil {
		return fmt.Errorf("unable to parse response: %w", err)
	}

	if keepAliveResponse.Status == "SUCCESS" && len(keepAliveResponse.SessionToken) == 44 {
		r.SessionToken = keepAliveResponse.SessionToken
		return nil
	}

	return fmt.Errorf("malformed response: %s, error: %s, token: %s",
		keepAliveResponse.Status, keepAliveResponse.Error, keepAliveResponse.SessionToken,
	)
}

func (r *RestClient) logout() error {
	logoutUrl := "https://identitysso.betfair.com.au/api/logout"

	req, err := http.NewRequest("POST", logoutUrl, nil)
	if err != nil {
		return fmt.Errorf("unable to build request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Application", r.creds.AppKey)
	req.Header.Set("X-Authentication", r.SessionToken)

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("unable to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("unable to read response body: %w", err)
	}

	var logoutResponse LogoutResponse
	err = json.Unmarshal(body, &logoutResponse)
	if err != nil {
		return fmt.Errorf("unable to parse response: %w", err)
	}

	if logoutResponse.Status == "SUCCESS" {
		return nil
	}

	return fmt.Errorf("malformed response: %s, error: %s", logoutResponse.Status, logoutResponse.Error)
}
