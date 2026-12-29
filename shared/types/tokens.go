package types

import (
	"crypto/rand"
	"crypto/sha256"
	"time"
)

type Token struct {
	Plaintext string
	Hash      []byte
	UserID    int64
	Expiry    time.Time
	Scope     string
}

type TokenScope string

var (
	TokenScopeActivation     TokenScope = "activation"
	TokenScopeAuthentication TokenScope = "authentication"
	TokenScopePasswordReset  TokenScope = "password-reset"
)

func CreateScopedToken(userID UserID, ttl time.Duration, scope TokenScope) (Token, error) {
	token := Token{
		Plaintext: rand.Text(),
		UserID:    int64(userID),
		Expiry:    time.Now().Add(ttl),
		Scope:     string(scope),
	}

	hash := sha256.Sum256([]byte(token.Plaintext))
	token.Hash = hash[:]

	return token, nil
}
