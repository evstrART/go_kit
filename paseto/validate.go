package paseto

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/vk-rv/pvx"
)

func ValidateTokenWithCustomClaims(pasetoType PasetoType, token string, key []byte) (map[string]any, error) {
	var claims mapClaims
	var tokenResult *pvx.Token

	switch pasetoType {
	case V4Local:
		if len(key) != V4LocalKeySize {
			return nil, fmt.Errorf("key must be %d bytes for v4.local", V4LocalKeySize)
		}
		symKey := pvx.NewSymmetricKey(key, pvx.Version4)
		tokenResult = pvx.NewPV4Local().Decrypt(token, symKey)
	case V4Public:
		if len(key) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("key must be %d bytes for v4.public", ed25519.PublicKeySize)
		}
		publicKey := ed25519.PublicKey(key)
		pk := pvx.NewAsymmetricPublicKey(publicKey, pvx.Version4)
		tokenResult = pvx.NewPV4Public().Verify(token, pk)
	default:
		return nil, fmt.Errorf("unsupported PASETO type: %d", pasetoType)
	}

	if tokenResult.Err() != nil {
		return nil, fmt.Errorf("failed to process token: %w", tokenResult.Err())
	}

	claims = make(mapClaims)
	if err := tokenResult.ScanClaims(&claims); err != nil {
		var validationErr *pvx.ValidationError
		if errors.As(err, &validationErr) && validationErr.HasExpiredErr() {
			return nil, ErrTokenExpired
		}

		return nil, fmt.Errorf("failed to scan claims: %w", err)
	}

	return map[string]any(claims), nil
}

func ValidateToken(pasetoType PasetoType, token string, key []byte) (TokenInfo, error) {
	claims, err := ValidateTokenWithCustomClaims(pasetoType, token, key)
	if err != nil {
		return TokenInfo{}, err
	}

	subject, ok := claims["sub"].(string)
	if !ok {
		return TokenInfo{}, fmt.Errorf("error with parsing subject claim: %T", claims["sub"])
	}

	var expiresAt time.Time
	if value, ok := claims["exp"].(float64); ok {
		expiresAt = time.Unix(int64(value), 0)
	} else if value, ok := claims["exp"].(int64); ok {
		expiresAt = time.Unix(value, 0)
	} else {
		return TokenInfo{}, fmt.Errorf("error with parsing exp claim: %T", claims["exp"])
	}

	var issuedAt time.Time
	if value, ok := claims["iat"].(float64); ok {
		issuedAt = time.Unix(int64(value), 0)
	} else if value, ok := claims["iat"].(int64); ok {
		issuedAt = time.Unix(value, 0)
	} else {
		return TokenInfo{}, fmt.Errorf("error with parsing iat claim: %T", claims["iat"])
	}

	return TokenInfo{
		Subject:   subject,
		ExpiresAt: expiresAt,
		IssuedAt:  issuedAt,
	}, nil
}
