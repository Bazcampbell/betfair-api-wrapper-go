// internal/credentials/credential.go

package credentials

import "crypto/tls"

type BetfairCredentials struct {
	Username    string
	Password    string
	AppKey      string
	Certificate tls.Certificate // ready-to-use parsed cert+key
	CertPEM     []byte          // optional: raw bytes
	KeyPEM      []byte
}
