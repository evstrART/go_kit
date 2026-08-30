package aes

import (
	"context"

	"github.com/evstrART/go_kit/logger"
)

type aesEncoder struct{}

func NewEncoder() Encoder {
	return &aesEncoder{}
}

func (e *aesEncoder) Encode(ctx context.Context, secretKey []byte, data []byte) ([]byte, error) {
	return encode(ctx, secretKey, data)
}

func (e *aesEncoder) Decode(ctx context.Context, key []byte, data []byte) ([]byte, error) {
	cipherText, nonce, err := extractNonce(data)
	if err != nil {
		return nil, err
	}

	decoded, err := decode(ctx, key, cipherText, nonce)
	if err != nil {
		logger.Errorf(ctx, logger.P0, "error while decoding: %s", err.Error())

		return nil, err
	}

	return decoded, nil
}
