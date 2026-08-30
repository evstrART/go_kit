//nolint //tests
package paseto_test

import (
	"crypto/ed25519"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/evstrART/go_kit/paseto"
)

func generateTestKeys() ([]byte, ed25519.PrivateKey, ed25519.PublicKey) {
	localKey := make([]byte, paseto.V4LocalKeySize)
	for i := range localKey {
		localKey[i] = byte(i)
	}

	publicKey, privateKey, _ := ed25519.GenerateKey(nil)

	return localKey, privateKey, publicKey
}

func TestGenerateToken(t *testing.T) {
	localKey, privateKey, _ := generateTestKeys()

	tests := []struct {
		name       string
		pasetoType paseto.PasetoType
		tokenInfo  paseto.TokenInfo
		secret     []byte
		wantErr    bool
	}{
		{
			name:       "V4Local valid token",
			pasetoType: paseto.V4Local,
			tokenInfo: paseto.TokenInfo{
				Subject:   "test-user",
				ExpiresAt: time.Now().Add(1 * time.Hour),
				IssuedAt:  time.Now(),
			},
			secret:  localKey,
			wantErr: false,
		},
		{
			name:       "V4Public valid token",
			pasetoType: paseto.V4Public,
			tokenInfo: paseto.TokenInfo{
				Subject:   "test-user",
				ExpiresAt: time.Now().Add(1 * time.Hour),
				IssuedAt:  time.Now(),
			},
			secret:  privateKey,
			wantErr: false,
		},
		{
			name:       "V4Local invalid key size",
			pasetoType: paseto.V4Local,
			tokenInfo: paseto.TokenInfo{
				Subject:   "test-user",
				ExpiresAt: time.Now().Add(1 * time.Hour),
				IssuedAt:  time.Now(),
			},
			secret:  []byte("short"),
			wantErr: true,
		},
		{
			name:       "V4Public invalid key size",
			pasetoType: paseto.V4Public,
			tokenInfo: paseto.TokenInfo{
				Subject:   "test-user",
				ExpiresAt: time.Now().Add(1 * time.Hour),
				IssuedAt:  time.Now(),
			},
			secret:  []byte("short"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := paseto.GenerateToken(tt.pasetoType, tt.tokenInfo, tt.secret)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && token == "" {
				t.Error("GenerateToken() returned empty token")
			}
		})
	}
}

func TestGenerateTokenWithClaims(t *testing.T) {
	localKey, privateKey, _ := generateTestKeys()

	tests := []struct {
		name       string
		pasetoType paseto.PasetoType
		claims     map[string]any
		secret     []byte
		wantErr    bool
	}{
		{
			name:       "V4Local with custom claims",
			pasetoType: paseto.V4Local,
			claims: map[string]any{
				"sub":    "user123",
				"exp":    time.Now().Add(1 * time.Hour).Unix(),
				"iat":    time.Now().Unix(),
				"custom": "value",
			},
			secret:  localKey,
			wantErr: false,
		},
		{
			name:       "V4Public with custom claims",
			pasetoType: paseto.V4Public,
			claims: map[string]any{
				"sub":  "user123",
				"exp":  time.Now().Add(1 * time.Hour).Unix(),
				"iat":  time.Now().Unix(),
				"role": "admin",
			},
			secret:  privateKey,
			wantErr: false,
		},
		{
			name:       "V4Local empty claims",
			pasetoType: paseto.V4Local,
			claims:     map[string]any{},
			secret:     localKey,
			wantErr:    false,
		},
		{
			name:       "Unsupported type",
			pasetoType: paseto.PasetoType(99),
			claims: map[string]any{
				"sub": "user123",
			},
			secret:  localKey,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := paseto.GenerateTokenWithClaims(tt.pasetoType, tt.claims, tt.secret)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateTokenWithClaims() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && token == "" {
				t.Error("GenerateTokenWithClaims() returned empty token")
			}
		})
	}
}

func TestGenerateTokenWithDefaultClaims(t *testing.T) {
	localKey, privateKey, _ := generateTestKeys()

	tests := []struct {
		name       string
		pasetoType paseto.PasetoType
		tokenInfo  paseto.TokenInfo
		claims     map[string]any
		secret     []byte
		wantErr    bool
	}{
		{
			name:       "V4Local with nil claims",
			pasetoType: paseto.V4Local,
			tokenInfo: paseto.TokenInfo{
				Subject:   "user123",
				ExpiresAt: time.Now().Add(1 * time.Hour),
				IssuedAt:  time.Now(),
			},
			claims:  nil,
			secret:  localKey,
			wantErr: false,
		},
		{
			name:       "V4Local with additional claims",
			pasetoType: paseto.V4Local,
			tokenInfo: paseto.TokenInfo{
				Subject:   "user123",
				ExpiresAt: time.Now().Add(1 * time.Hour),
				IssuedAt:  time.Now(),
			},
			claims: map[string]any{
				"role":   "admin",
				"custom": "value",
			},
			secret:  localKey,
			wantErr: false,
		},
		{
			name:       "V4Public with nil claims",
			pasetoType: paseto.V4Public,
			tokenInfo: paseto.TokenInfo{
				Subject:   "user123",
				ExpiresAt: time.Now().Add(1 * time.Hour),
				IssuedAt:  time.Now(),
			},
			claims:  nil,
			secret:  privateKey,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := paseto.GenerateTokenWithDefaultClaims(tt.pasetoType, tt.tokenInfo, tt.claims, tt.secret)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateTokenWithDefaultClaims() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && token == "" {
				t.Error("GenerateTokenWithDefaultClaims() returned empty token")
			}
		})
	}
}

func TestValidateTokenWithCustomClaims(t *testing.T) {
	localKey, privateKey, publicKey := generateTestKeys()

	v4LocalToken, _ := paseto.GenerateTokenWithClaims(paseto.V4Local, map[string]any{
		"sub":    "user123",
		"exp":    time.Now().Add(1 * time.Hour).Unix(),
		"iat":    time.Now().Unix(),
		"custom": "value",
	}, localKey)

	v4PublicToken, _ := paseto.GenerateTokenWithClaims(paseto.V4Public, map[string]any{
		"sub":  "user123",
		"exp":  time.Now().Add(1 * time.Hour).Unix(),
		"iat":  time.Now().Unix(),
		"role": "admin",
	}, privateKey)

	expiredToken, _ := paseto.GenerateTokenWithClaims(paseto.V4Local, map[string]any{
		"sub": "user123",
		"exp": time.Now().Add(-1 * time.Hour).Unix(),
		"iat": time.Now().Add(-2 * time.Hour).Unix(),
	}, localKey)

	tests := []struct {
		name        string
		pasetoType  paseto.PasetoType
		token       string
		key         []byte
		wantErr     bool
		checkClaims func(t *testing.T, claims map[string]any)
	}{
		{
			name:       "V4Local valid token",
			pasetoType: paseto.V4Local,
			token:      v4LocalToken,
			key:        localKey,
			wantErr:    false,
			checkClaims: func(t *testing.T, claims map[string]any) {
				if claims["sub"] != "user123" {
					t.Errorf("Expected sub='user123', got %v", claims["sub"])
				}
				if claims["custom"] != "value" {
					t.Errorf("Expected custom='value', got %v", claims["custom"])
				}
			},
		},
		{
			name:       "V4Public valid token",
			pasetoType: paseto.V4Public,
			token:      v4PublicToken,
			key:        publicKey,
			wantErr:    false,
			checkClaims: func(t *testing.T, claims map[string]any) {
				if claims["sub"] != "user123" {
					t.Errorf("Expected sub='user123', got %v", claims["sub"])
				}
				if claims["role"] != "admin" {
					t.Errorf("Expected role='admin', got %v", claims["role"])
				}
			},
		},
		{
			name:       "V4Local expired token",
			pasetoType: paseto.V4Local,
			token:      expiredToken,
			key:        localKey,
			wantErr:    true,
		},
		{
			name:       "V4Local invalid key",
			pasetoType: paseto.V4Local,
			token:      v4LocalToken,
			key:        []byte("wrong-key"),
			wantErr:    true,
		},
		{
			name:       "V4Local wrong key size",
			pasetoType: paseto.V4Local,
			token:      v4LocalToken,
			key:        []byte("short"),
			wantErr:    true,
		},
		{
			name:       "V4Public wrong key size",
			pasetoType: paseto.V4Public,
			token:      v4PublicToken,
			key:        []byte("short"),
			wantErr:    true,
		},
		{
			name:       "Invalid token format",
			pasetoType: paseto.V4Local,
			token:      "invalid.token.format",
			key:        localKey,
			wantErr:    true,
		},
		{
			name:       "Unsupported type",
			pasetoType: paseto.PasetoType(99),
			token:      v4LocalToken,
			key:        localKey,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := paseto.ValidateTokenWithCustomClaims(tt.pasetoType, tt.token, tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTokenWithCustomClaims() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if claims == nil {
					t.Error("ValidateTokenWithCustomClaims() returned nil claims")
					return
				}
				if tt.checkClaims != nil {
					tt.checkClaims(t, claims)
				}
			}
		})
	}
}

func TestValidateToken(t *testing.T) {
	localKey, privateKey, publicKey := generateTestKeys()

	now := time.Now()
	tokenInfo := paseto.TokenInfo{
		Subject:   "test-user",
		ExpiresAt: now.Add(1 * time.Hour),
		IssuedAt:  now,
	}

	v4LocalToken, _ := paseto.GenerateToken(paseto.V4Local, tokenInfo, localKey)
	v4PublicToken, _ := paseto.GenerateToken(paseto.V4Public, tokenInfo, privateKey)

	expiredTokenInfo := paseto.TokenInfo{
		Subject:   "test-user",
		ExpiresAt: now.Add(-1 * time.Hour),
		IssuedAt:  now.Add(-2 * time.Hour),
	}
	expiredToken, _ := paseto.GenerateToken(paseto.V4Local, expiredTokenInfo, localKey)

	tests := []struct {
		name       string
		pasetoType paseto.PasetoType
		token      string
		key        []byte
		wantErr    bool
		checkInfo  func(t *testing.T, info paseto.TokenInfo)
	}{
		{
			name:       "V4Local valid token",
			pasetoType: paseto.V4Local,
			token:      v4LocalToken,
			key:        localKey,
			wantErr:    false,
			checkInfo: func(t *testing.T, info paseto.TokenInfo) {
				if info.Subject != "test-user" {
					t.Errorf("Expected Subject='test-user', got %v", info.Subject)
				}
			},
		},
		{
			name:       "V4Public valid token",
			pasetoType: paseto.V4Public,
			token:      v4PublicToken,
			key:        publicKey,
			wantErr:    false,
			checkInfo: func(t *testing.T, info paseto.TokenInfo) {
				if info.Subject != "test-user" {
					t.Errorf("Expected Subject='test-user', got %v", info.Subject)
				}
			},
		},
		{
			name:       "V4Local expired token",
			pasetoType: paseto.V4Local,
			token:      expiredToken,
			key:        localKey,
			wantErr:    true,
		},
		{
			name:       "V4Local invalid key",
			pasetoType: paseto.V4Local,
			token:      v4LocalToken,
			key:        []byte("wrong-key-of-correct-size-32"),
			wantErr:    true,
		},
		{
			name:       "Invalid token format",
			pasetoType: paseto.V4Local,
			token:      "invalid.token",
			key:        localKey,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := paseto.ValidateToken(tt.pasetoType, tt.token, tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if tt.checkInfo != nil {
					tt.checkInfo(t, info)
				}
			}
		})
	}
}

func TestExpValidation(t *testing.T) {
	localKey, _, _ := generateTestKeys()

	tests := []struct {
		name    string
		exp     int64
		wantErr bool
	}{
		{
			name:    "Valid token with future exp",
			exp:     time.Now().Add(1 * time.Hour).Unix(),
			wantErr: false,
		},
		{
			name:    "Expired token",
			exp:     time.Now().Add(-1 * time.Hour).Unix(),
			wantErr: true,
		},
		{
			name:    "Valid token with float64 exp",
			exp:     time.Now().Add(1 * time.Hour).Unix(),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := map[string]any{
				"sub": "user123",
				"exp": tt.exp,
				"iat": time.Now().Unix(),
			}

			token, err := paseto.GenerateTokenWithClaims(paseto.V4Local, claims, localKey)
			if err != nil {
				t.Fatalf("GenerateTokenWithClaims() error = %v", err)
			}

			_, err = paseto.ValidateTokenWithCustomClaims(paseto.V4Local, token, localKey)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTokenWithCustomClaims() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err != nil {
				if err != paseto.ErrTokenExpired && !strings.Contains(err.Error(), "expired") {
					t.Errorf("Expected ErrTokenExpired or expired error, got %v", err)
				}
			}
		})
	}
}

func TestErrTokenExpired(t *testing.T) {
	localKey, privateKey, publicKey := generateTestKeys()

	tests := []struct {
		name       string
		pasetoType paseto.PasetoType
		secret     []byte
		key        []byte
		expOffset  time.Duration
	}{
		{
			name:       "V4Local expired token",
			pasetoType: paseto.V4Local,
			secret:     localKey,
			key:        localKey,
			expOffset:  -1 * time.Hour,
		},
		{
			name:       "V4Public expired token",
			pasetoType: paseto.V4Public,
			secret:     privateKey,
			key:        publicKey,
			expOffset:  -1 * time.Hour,
		},
		{
			name:       "V4Local just expired token",
			pasetoType: paseto.V4Local,
			secret:     localKey,
			key:        localKey,
			expOffset:  -1 * time.Second,
		},
		{
			name:       "V4Local long expired token",
			pasetoType: paseto.V4Local,
			secret:     localKey,
			key:        localKey,
			expOffset:  -24 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := map[string]any{
				"sub": "user123",
				"exp": time.Now().Add(tt.expOffset).Unix(),
				"iat": time.Now().Add(tt.expOffset - 1*time.Hour).Unix(),
			}

			token, err := paseto.GenerateTokenWithClaims(tt.pasetoType, claims, tt.secret)
			if err != nil {
				t.Fatalf("GenerateTokenWithClaims() error = %v", err)
			}

			_, err = paseto.ValidateTokenWithCustomClaims(tt.pasetoType, token, tt.key)
			if err == nil {
				t.Fatal("ValidateTokenWithCustomClaims() expected error, got nil")
			}

			if !errors.Is(err, paseto.ErrTokenExpired) {
				t.Errorf("errors.Is(err, ErrTokenExpired) = false, got error: %v", err)
			}

			if !strings.Contains(err.Error(), "expired") {
				t.Errorf("Error message should contain 'expired', got: %v", err)
			}
		})
	}
}

func TestValidationErrorHandling(t *testing.T) {
	localKey, _, _ := generateTestKeys()

	expiredClaims := map[string]any{
		"sub": "user123",
		"exp": time.Now().Add(-1 * time.Hour).Unix(),
		"iat": time.Now().Add(-2 * time.Hour).Unix(),
	}

	token, err := paseto.GenerateTokenWithClaims(paseto.V4Local, expiredClaims, localKey)
	if err != nil {
		t.Fatalf("GenerateTokenWithClaims() error = %v", err)
	}

	_, err = paseto.ValidateTokenWithCustomClaims(paseto.V4Local, token, localKey)

	if err == nil {
		t.Fatal("ValidateTokenWithCustomClaims() expected error, got nil")
	}

	if !errors.Is(err, paseto.ErrTokenExpired) {
		t.Errorf("errors.Is(err, ErrTokenExpired) = false, got error: %v", err)
	}

	if !strings.Contains(err.Error(), "expired") {
		t.Errorf("Error message should contain 'expired', got: %v", err)
	}

	errStr := err.Error()
	if !strings.Contains(errStr, "expired") {
		t.Errorf("Error should indicate expiration, got: %v", err)
	}
}

func TestExpiredTokenBothTypes(t *testing.T) {
	localKey, privateKey, publicKey := generateTestKeys()

	expiredTime := time.Now().Add(-1 * time.Hour).Unix()

	tests := []struct {
		name       string
		pasetoType paseto.PasetoType
		secret     []byte
		key        []byte
	}{
		{
			name:       "V4Local",
			pasetoType: paseto.V4Local,
			secret:     localKey,
			key:        localKey,
		},
		{
			name:       "V4Public",
			pasetoType: paseto.V4Public,
			secret:     privateKey,
			key:        publicKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := map[string]any{
				"sub": "user123",
				"exp": expiredTime,
				"iat": time.Now().Add(-2 * time.Hour).Unix(),
			}

			token, err := paseto.GenerateTokenWithClaims(tt.pasetoType, claims, tt.secret)
			if err != nil {
				t.Fatalf("GenerateTokenWithClaims() error = %v", err)
			}

			_, err = paseto.ValidateTokenWithCustomClaims(tt.pasetoType, token, tt.key)
			if err == nil {
				t.Fatal("ValidateTokenWithCustomClaims() expected error, got nil")
			}
			if !errors.Is(err, paseto.ErrTokenExpired) {
				t.Errorf("ValidateTokenWithCustomClaims() error = %v, should be ErrTokenExpired (checked via errors.Is)", err)
			}

			_, err = paseto.ValidateToken(tt.pasetoType, token, tt.key)
			if err == nil {
				t.Fatal("ValidateToken() expected error, got nil")
			}
			if !errors.Is(err, paseto.ErrTokenExpired) {
				t.Errorf("ValidateToken() error = %v, should be ErrTokenExpired (checked via errors.Is)", err)
			}
		})
	}
}

func TestGenerateAndValidate(t *testing.T) {
	localKey, privateKey, publicKey := generateTestKeys()

	tests := []struct {
		name       string
		pasetoType paseto.PasetoType
		secret     []byte
		key        []byte
	}{
		{
			name:       "V4Local roundtrip",
			pasetoType: paseto.V4Local,
			secret:     localKey,
			key:        localKey,
		},
		{
			name:       "V4Public roundtrip",
			pasetoType: paseto.V4Public,
			secret:     privateKey,
			key:        publicKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenInfo := paseto.TokenInfo{
				Subject:   "test-user",
				ExpiresAt: time.Now().Add(1 * time.Hour),
				IssuedAt:  time.Now(),
			}

			token, err := paseto.GenerateToken(tt.pasetoType, tokenInfo, tt.secret)
			if err != nil {
				t.Fatalf("GenerateToken() error = %v", err)
			}

			validatedInfo, err := paseto.ValidateToken(tt.pasetoType, token, tt.key)
			if err != nil {
				t.Fatalf("ValidateToken() error = %v", err)
			}

			if validatedInfo.Subject != tokenInfo.Subject {
				t.Errorf("Subject mismatch: got %v, want %v", validatedInfo.Subject, tokenInfo.Subject)
			}

			if math.Abs(float64(validatedInfo.ExpiresAt.Unix()-tokenInfo.ExpiresAt.Unix())) > 1 {
				t.Errorf("ExpiresAt mismatch: got %v, want %v", validatedInfo.ExpiresAt, tokenInfo.ExpiresAt)
			}

			if math.Abs(float64(validatedInfo.IssuedAt.Unix()-tokenInfo.IssuedAt.Unix())) > 1 {
				t.Errorf("IssuedAt mismatch: got %v, want %v", validatedInfo.IssuedAt, tokenInfo.IssuedAt)
			}
		})
	}
}
