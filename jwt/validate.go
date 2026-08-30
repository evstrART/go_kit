package jwt

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"

	"github.com/evstrART/go_kit/logger"
)

func ValidateToken(tokenValue string, secret []byte) (TokenInfo, error) {
	claims, err := ValidateTokenWithCustomClaims(tokenValue, secret)
	if err != nil {
		return TokenInfo{}, err
	}

	subject, ok := claims["sub"].(string)
	if !ok {
		return TokenInfo{}, errors.New("error with parsing subject claim: " + fmt.Sprintf("%T", claims["sub"]))
	}

	var expiresAt time.Time
	if value, ok := claims["exp"].(float64); !ok {
		return TokenInfo{}, errors.New("error with parsing exp claim: " + fmt.Sprintf("%T", claims["exp"]))
	} else {
		expiresAt = time.Unix(int64(value), 0)
	}

	var issuedAt time.Time
	if value, ok := claims["iat"].(float64); !ok {
		return TokenInfo{}, errors.New("error with parsing iat claim: " + fmt.Sprintf("%T", claims["iat"]))
	} else {
		issuedAt = time.Unix(int64(value), 0)
	}

	tokenType, ok := claims["token_type"].(string)
	if !ok {
		return TokenInfo{},
			errors.New("error with parsing token_type claim: " + fmt.Sprintf("%T", claims["token_type"]))
	}

	return TokenInfo{
		Subject:   subject,
		ExpiresAt: expiresAt,
		IssuedAt:  issuedAt,
		TokenType: TokenType(tokenType),
	}, nil
}

func ValidateTokenWithCustomClaims(tokenValue string, secret []byte) (map[string]any, error) {
	return validateTokenWithCustomClaims(tokenValue, secret, false)
}

func validateTokenWithCustomClaims(
	tokenValue string,
	secret []byte,
	ignoreBadSignature bool,
) (map[string]any, error) {
	token, err := jwt.Parse(tokenValue, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return secret, nil
	})
	if err != nil {
		jwtErr := &jwt.ValidationError{}
		ok := errors.As(err, &jwtErr)
		if !ok {
			return nil, err
		}
		switch jwtErr.Errors {
		case jwt.ValidationErrorExpired:
			return nil, ErrTokenExpired
		case jwt.ValidationErrorMalformed:
			return nil, ErrInvalidToken
		case jwt.ValidationErrorSignatureInvalid:
			if !ignoreBadSignature {
				return nil, ErrInvalidToken
			}
		default:
			logger.Warn(context.Background(), "unexpected jwt validation error: "+err.Error())

			return nil, ErrInvalidToken
		}
	}

	if !token.Valid && !ignoreBadSignature {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("expected mapClaims but got another")
	}

	return claims, nil
}
