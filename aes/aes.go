package aes

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"

	"github.com/evstrART/go_kit/logger"
)

type EncryptionAlgorithm uint8

const (
	encryptionAlgorithmAes EncryptionAlgorithm = iota
)

const (
	NonceSize          = 12
	KeyAndCiperIDsSize = 2
)

type EncoderWithMetaInfo interface {
	EncodeWithMeta(ctx context.Context, data []byte) ([]byte, error)
	DecodeWithMeta(ctx context.Context, data []byte) ([]byte, error)
}

type Encoder interface {
	Encode(ctx context.Context, secretKey []byte, data []byte) ([]byte, error)
	Decode(ctx context.Context, secretKey []byte, data []byte) ([]byte, error)
}

func encode(ctx context.Context, key []byte, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		logger.Errorf(ctx, logger.P0, "error while creating new cipher: %s", err.Error())

		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		logger.Errorf(ctx, logger.P0, "error while creating new GCM: %s", err.Error())

		return nil, err
	}

	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		logger.Errorf(ctx, logger.P0, "error while fill nonce: %s", err.Error())

		return nil, err
	}

	encoded := aesgcm.Seal(nil, nonce, data, nil)
	encoded = append(encoded, nonce...)

	return encoded, nil
}

func decode(ctx context.Context, decipherKey []byte, cipherText []byte, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(decipherKey)
	if err != nil {
		logger.Errorf(ctx, logger.P0, "error while creating new cipher: %s", err.Error())

		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		logger.Errorf(ctx, logger.P0, "error while creating new GCM: %s", err.Error())

		return nil, err
	}

	decoded, err := aesgcm.Open(nil, nonce, cipherText, nil)
	if err != nil {
		logger.Errorf(ctx, logger.P0, "error while decoding: %s", err.Error())

		return nil, err
	}

	return decoded, nil
}

func extractNonce(data []byte) (cipherText []byte, nonce []byte, err error) {
	totalLen := len(data)

	if totalLen < NonceSize {
		err = errors.New("failed to decode, data too short")

		return
	}

	nonceStart := totalLen - NonceSize

	cipherText = data[:nonceStart]
	nonce = data[nonceStart : nonceStart+NonceSize]

	return
}
