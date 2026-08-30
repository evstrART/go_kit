package jwt_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/evstrART/go_kit/jwt"
)

func TestGenerateTokenWithClaims(t *testing.T) {
	secret := "test"
	claims := map[string]any{
		"test":  "test",
		"test1": "test1",
	}

	token, err := jwt.GenerateTokenWithClaims(claims, []byte(secret))
	if err != nil {
		t.Error("unexpected error: " + err.Error())
	}

	newClaims, err := jwt.ValidateTokenWithCustomClaims(token, []byte(secret))
	if err != nil {
		t.Error("unexpected error: " + err.Error())
	}

	if !reflect.DeepEqual(claims, newClaims) {
		t.Errorf("claims and newClaims is different: %v vs %v", claims, newClaims)
	}
}

func TestGenerateToken(t *testing.T) {
	secret := "test2"
	tokenInfo := jwt.TokenInfo{
		TokenType: jwt.AccessToken,
		Subject:   "test",
		ExpiresAt: time.Now().Add(1 * time.Hour).Round(time.Second),
		IssuedAt:  time.Now().Round(time.Second).Add(-1 * time.Second),
	}

	token, err := jwt.GenerateToken(tokenInfo, []byte(secret))
	if err != nil {
		t.Error("unexpected error: " + err.Error())
	}

	t.Log(token)

	newTokenInfo, err := jwt.ValidateToken(token, []byte(secret))
	if err != nil {
		t.Error("unexpected error: " + err.Error())
	}

	if !reflect.DeepEqual(tokenInfo, newTokenInfo) {
		t.Errorf("tokenInfo and newTokenInfo is different: %v vs %v", tokenInfo, newTokenInfo)
	}
}

func TestValidateTokenWithBadSecret(t *testing.T) {
	secret := "test1"
	tokenInfo := jwt.TokenInfo{
		TokenType: jwt.AccessToken,
		Subject:   "test",
		ExpiresAt: time.Now().Add(1 * time.Hour).Round(time.Second),
		IssuedAt:  time.Now().Round(time.Second).Add(-1 * time.Second),
	}

	token, err := jwt.GenerateToken(tokenInfo, []byte(secret))
	if err != nil {
		t.Error("unexpected error: " + err.Error())
	}

	t.Log(token)

	_, err = jwt.ValidateToken(token, []byte(secret+"a"))
	if err == nil {
		t.Error("expected error but nothing got")
	} else if !errors.Is(err, jwt.ErrInvalidToken) {
		t.Error("unexpected error: " + err.Error())
	}
}

func TestValidateWithClaimsWithBadSecret(t *testing.T) {
	secret := "test2"
	claims := map[string]any{
		"test":  "test",
		"test1": "test1",
	}

	token, err := jwt.GenerateTokenWithClaims(claims, []byte(secret))
	if err != nil {
		t.Error("unexpected error: " + err.Error())
	}

	_, err = jwt.ValidateTokenWithCustomClaims(token, []byte(secret+"a"))
	if err == nil {
		t.Error("expected error but nothing got")
	} else if !errors.Is(err, jwt.ErrInvalidToken) {
		t.Error("unexpected error: " + err.Error())
		t.Errorf("%T", err)
	}
}

func TestTokenExpired(t *testing.T) {
	secret := "test1"
	tokenInfo := jwt.TokenInfo{
		TokenType: jwt.AccessToken,
		Subject:   "test",
		ExpiresAt: time.Now().Add(-1 * time.Hour).Round(time.Second),
		IssuedAt:  time.Now().Add(-2 * time.Hour).Round(time.Second).Add(-1 * time.Second),
	}

	token, err := jwt.GenerateToken(tokenInfo, []byte(secret))
	if err != nil {
		t.Error("unexpected error: " + err.Error())
	}

	t.Log(token)

	_, err = jwt.ValidateToken(token, []byte(secret))
	if err == nil {
		t.Error("expected error but nothing got")
	} else if !errors.Is(err, jwt.ErrTokenExpired) {
		t.Error("unexpected error: " + err.Error())
	}
}

func TestGetStringClaim(t *testing.T) {
	for _, test := range []struct {
		Name           string
		Claim          any
		ExpectedResult string
	}{
		{
			Name:           "Simple getting",
			Claim:          "test",
			ExpectedResult: "test",
		},
		{
			Name:           "Getting incorrect claim",
			Claim:          12314,
			ExpectedResult: "",
		},
	} {
		result := jwt.GetStringClaim(test.Claim)

		if test.ExpectedResult != result {
			t.Fatalf("unexpected result (test-name: %v): expected %v but got %v",
				test.Name,
				test.ExpectedResult, result,
			)
		}
	}
}

func TestGetNumericClaim(t *testing.T) {
	for _, test := range []struct {
		Name           string
		Claim          any
		ExpectedResult int
	}{
		{
			Name:           "Simple getting",
			Claim:          123,
			ExpectedResult: 123,
		},
		{
			Name:           "Getting incorrect claim",
			Claim:          "12314",
			ExpectedResult: 0,
		},
	} {
		result := jwt.GetNumericClaim[int](test.Claim)

		if test.ExpectedResult != result {
			t.Fatalf("unexpected result (test-name: %v): expected %v but got %v",
				test.Name,
				test.ExpectedResult, result,
			)
		}
	}
}
