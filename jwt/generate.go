package jwt

import (
	"errors"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

func GenerateToken(tokenInfo TokenInfo, secret []byte) (string, error) {
	claims := map[string]any{
		"sub":        tokenInfo.Subject,
		"exp":        jwt.NewNumericDate(tokenInfo.ExpiresAt),
		"iat":        jwt.NewNumericDate(tokenInfo.IssuedAt),
		"jti":        uuid.New(),
		"token_type": tokenInfo.TokenType,
	}

	return GenerateTokenWithClaims(claims, secret)
}

func GenerateTokenWithClaims(claims map[string]any, secret []byte) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(claims))
	signed, err := token.SignedString(secret)
	if err != nil {
		return "", errors.New("error with signing token: " + err.Error())
	}

	return signed, nil
}

// GenerateTokenWithDefaultClaims rewrites sub, exp, iat, jti, token_type claims using tokenInfo
// Use nil claims for using fields only from token info
func GenerateTokenWithDefaultClaims(tokenInfo TokenInfo, claims map[string]any, secret []byte) (string, error) {
	if claims == nil {
		claims = map[string]any{}
	}

	claims["sub"] = tokenInfo.Subject
	claims["exp"] = jwt.NewNumericDate(tokenInfo.ExpiresAt)
	claims["iat"] = jwt.NewNumericDate(tokenInfo.IssuedAt)
	claims["jti"] = uuid.New()
	claims["token_type"] = tokenInfo.TokenType

	return GenerateTokenWithClaims(claims, secret)
}
