package types

import "time"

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
