package paseto

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vk-rv/pvx"
)

type PasetoType int

const (
	V4Local PasetoType = iota + 1
	V4Public
)

const (
	V4LocalKeySize = 32
)

type mapClaims map[string]any

func (m mapClaims) Valid() error {
	exp, ok := m["exp"].(float64)
	if !ok || exp > 0 && float64(time.Now().Unix()) > exp {
		return ErrTokenExpired
	}

	return nil
}

func GenerateToken(pasetoType PasetoType, tokenInfo TokenInfo, secret []byte) (string, error) {
	claims := map[string]any{
		"sub": tokenInfo.Subject,
		"exp": tokenInfo.ExpiresAt.Unix(),
		"iat": tokenInfo.IssuedAt.Unix(),
		"jti": uuid.New().String(),
	}

	return GenerateTokenWithClaims(pasetoType, claims, secret)
}

func GenerateTokenWithClaims(pasetoType PasetoType, claims map[string]any, secret []byte) (string, error) {
	var token string
	var err error

	switch pasetoType {
	case V4Local:
		if len(secret) != V4LocalKeySize {
			return "", fmt.Errorf("key must be %d bytes for v4.local", V4LocalKeySize)
		}

		symKey := pvx.NewSymmetricKey(secret, pvx.Version4)
		token, err = pvx.NewPV4Local().Encrypt(symKey, mapClaims(claims))
	case V4Public:
		if len(secret) != ed25519.PrivateKeySize {
			return "", fmt.Errorf("key must be %d bytes for v4.public", ed25519.PrivateKeySize)
		}

		privateKey := ed25519.PrivateKey(secret)
		sk := pvx.NewAsymmetricSecretKey(privateKey, pvx.Version4)
		token, err = pvx.NewPV4Public().Sign(sk, mapClaims(claims))
	default:
		return "", fmt.Errorf("unsupported PASETO type: %d", pasetoType)
	}

	if err != nil {
		return "", errors.New("error with signing token: " + err.Error())
	}

	return token, nil
}

// GenerateTokenWithDefaultClaims rewrites sub, exp, iat, jti, token_type claims using tokenInfo
// Use nil claims for using fields only from token info
func GenerateTokenWithDefaultClaims(
	pasetoType PasetoType,
	tokenInfo TokenInfo,
	claims map[string]any,
	secret []byte,
) (string, error) {
	if claims == nil {
		claims = map[string]any{}
	}

	claims["sub"] = tokenInfo.Subject
	claims["exp"] = tokenInfo.ExpiresAt.Unix()
	claims["iat"] = tokenInfo.IssuedAt.Unix()
	claims["jti"] = uuid.New().String()

	return GenerateTokenWithClaims(pasetoType, claims, secret)
}
