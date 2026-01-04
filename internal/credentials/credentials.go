// internal/credentials/credentials.go
package credentials

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"os"
)

func LoadFromEnv() (*BetfairCredentials, error) {
	username := os.Getenv("BETFAIR_USERNAME")
	password := os.Getenv("BETFAIR_PASSWORD")
	appKey := os.Getenv("BETFAIR_APP_KEY")

	certB64 := os.Getenv("BETFAIR_CERT_BASE64")
	keyB64 := os.Getenv("BETFAIR_KEY_BASE64")

	if username == "" || password == "" || appKey == "" ||
		certB64 == "" || keyB64 == "" {
		return nil, fmt.Errorf("missing required Betfair environment variables")
	}

	certPEM, err := base64.StdEncoding.DecodeString(certB64)
	if err != nil {
		return nil, fmt.Errorf("invalid BETFAIR_CERT_BASE64: %w", err)
	}

	keyPEM, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return nil, fmt.Errorf("invalid BETFAIR_KEY_BASE64: %w", err)
	}

	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, fmt.Errorf("failed to parse cert/key pair: %w", err)
	}

	return &BetfairCredentials{
		Username:    username,
		Password:    password,
		AppKey:      appKey,
		Certificate: cert,
		CertPEM:     certPEM,
		KeyPEM:      keyPEM,
	}, nil
}
