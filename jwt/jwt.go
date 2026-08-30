package jwt

import (
	"time"
)

type TokenType string

const (
	AccessToken  = "access"
	RefreshToken = "refresh"
	ServiceToken = "service"
)

type TokenInfo struct {
	TokenType TokenType // token_type claim
	Subject   string    // sub claim
	ExpiresAt time.Time // exp claim
	IssuedAt  time.Time // iat claim
}
