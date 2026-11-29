package binance_credentials

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
)

type Cryptor struct {
	aead cipher.AEAD
}

func NewCryptor(key []byte) (*Cryptor, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}

	return &Cryptor{aead: aead}, nil
}

func (c *Cryptor) Encrypt(value string) []byte {
	return c.aead.Seal(nil, nil, []byte(value), nil)
}

func (c *Cryptor) Decrypt(encrypted []byte) (string, error) {
	plain, err := c.aead.Open(nil, nil, encrypted, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
