package aes_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"

	"github.com/evstrART/go_kit/aes"
)

func TestEncodeDecodeWithMeta(t *testing.T) {
	t.Parallel()

	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}

	encoder, err := aes.NewEncoderWithMeta(1, map[uint8][]byte{
		1: []byte(hex.EncodeToString(key)),
	}, aes.NewEncoder())
	if err != nil {
		t.Fatalf("NewEncoderWithMeta: %v", err)
	}

	plain := []byte(`{"url":"ldaps://ldap.example","bind_dn":"cn=admin"}`)
	enc, err := encoder.EncodeWithMeta(context.Background(), plain)
	if err != nil {
		t.Fatalf("EncodeWithMeta: %v", err)
	}

	got, err := encoder.DecodeWithMeta(context.Background(), enc)
	if err != nil {
		t.Fatalf("DecodeWithMeta: %v", err)
	}

	if !bytes.Equal(got, plain) {
		t.Fatalf("got %q, want %q", got, plain)
	}
}
