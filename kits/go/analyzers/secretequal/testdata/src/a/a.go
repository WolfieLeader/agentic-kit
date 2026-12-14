package a

import (
	"bytes"
	"crypto/hmac"
	"crypto/subtle"
	"strings"
)

type config struct {
	APIKey string
	Kind   int
}

func bad(token, want string, sig, expectedSignature []byte, cfg config, header string, mac []byte, hmacSum string) bool {
	if token == want { // want "compare secrets in constant time"
		return true
	}

	if bytes.Equal(sig, expectedSignature) { // want "compare secrets in constant time"
		return true
	}

	if header != cfg.APIKey { // want "compare secrets in constant time"
		return true
	}

	if strings.EqualFold(header, cfg.APIKey) { // want "compare secrets in constant time"
		return true
	}

	return string(mac) == string([]byte(hmacSum)) // want "compare secrets in constant time"
}

func good(token, want, name, other string, sig, expected []byte, a, b config) bool {
	if token == "" || len(token) == 0 {
		return false
	}

	if subtle.ConstantTimeCompare([]byte(token), []byte(want)) == 1 {
		return true
	}

	if hmac.Equal(sig, expected) {
		return true
	}

	if a.Kind == b.Kind {
		return true
	}

	const password = "fixed"

	return name == other && token != password
}
