package aes

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/evstrART/go_kit/logger"
)

type aesEncodeWithMeta struct {
	secretKeys   map[uint8][]byte
	currentKeyID uint8
	aesEncoder   Encoder
}

func NewEncoderWithMeta(currentKeyID uint8, secretKeys map[uint8][]byte, encoder Encoder) (EncoderWithMetaInfo, error) {
	for keyID, cipherKey := range secretKeys {
		byteKey, err := hexStrToBytes(string(cipherKey))
		if err != nil {
			logger.Errorf(context.Background(), logger.P0, "encryption key conversion error: %s", err)

			return nil, err
		}

		secretKeys[keyID] = byteKey
	}

	if _, ok := secretKeys[currentKeyID]; !ok {
		return nil, errors.New("submitted keyID is missing in map")
	}

	return &aesEncodeWithMeta{
		secretKeys:   secretKeys,
		currentKeyID: currentKeyID,
		aesEncoder:   encoder,
	}, nil
}

func (e *aesEncodeWithMeta) EncodeWithMeta(ctx context.Context, data []byte) ([]byte, error) {
	encoded, err := e.aesEncoder.Encode(ctx, e.secretKeys[e.currentKeyID], data)
	if err != nil {
		return nil, err
	}

	encoded = append(encoded, e.currentKeyID, uint8(encryptionAlgorithmAes))

	return encoded, nil
}

func (e *aesEncodeWithMeta) DecodeWithMeta(ctx context.Context, data []byte) ([]byte, error) {
	cipherText, keyID, err := extractMetaInfo(data)
	if err != nil {
		logger.Errorf(ctx, logger.P0, "extracting meta data error: %s", err)

		return nil, err
	}

	decipherKey, ok := e.secretKeys[keyID]
	if !ok {
		return nil, errors.New("data cannot be decrypted")
	}

	return e.aesEncoder.Decode(ctx, decipherKey, cipherText)
}

func extractMetaInfo(data []byte) (cipherText []byte, cipherKeyID uint8, err error) {
	totalLen := len(data)
	if totalLen < NonceSize+KeyAndCiperIDsSize {
		err = errors.New("failed to decode, data too short")

		return
	}

	nonceStart := totalLen - NonceSize - KeyAndCiperIDsSize

	cipherText = data[:nonceStart+NonceSize]
	cipherKeyID = data[nonceStart+NonceSize]

	return
}

func hexStrToBytes(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("hex string has odd length %d", len(s))
	}

	data, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("failed to decode hex: %w", err)
	}

	return data, nil
}
