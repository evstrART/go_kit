package paseto

import "time"

type TokenInfo struct {
	Subject   string    // sub claim
	ExpiresAt time.Time // exp claim
	IssuedAt  time.Time // iat claim
}
