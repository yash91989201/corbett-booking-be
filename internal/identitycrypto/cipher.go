// Package identitycrypto encrypts passenger identity values with a
// deployment-managed authenticated key. Ciphertext is bound to the booking,
// passenger and identity type so it cannot be moved between records.
package identitycrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

const (
	keySize   = 32
	nonceSize = 12
	version   = "booking-identity:v1"
)

var (
	ErrInvalidKey     = errors.New("identity encryption key must be 32 base64-encoded bytes")
	ErrMissingKeyID   = errors.New("identity encryption key id is required")
	ErrUnknownKeyID   = errors.New("identity ciphertext uses an unknown key id")
	ErrInvalidCipher  = errors.New("identity ciphertext is invalid")
	ErrEmptyPlaintext = errors.New("identity value is empty")
)

// Cipher encrypts and decrypts one passenger identity at a time with
// AES-256-GCM.
type Cipher struct {
	keyID string
	aead  cipher.AEAD
}

// New builds a Cipher from a base64-encoded 32-byte key and the identifier
// stored next to its ciphertext.
func New(keyBase64, keyID string) (*Cipher, error) {
	keyID = strings.TrimSpace(keyID)
	if keyID == "" {
		return nil, ErrMissingKeyID
	}
	key, err := decodeKey(keyBase64)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidKey, err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidKey, err)
	}
	return &Cipher{keyID: keyID, aead: aead}, nil
}

// KeyID is the identifier written next to every ciphertext from this Cipher.
func (c *Cipher) KeyID() string {
	return c.keyID
}

// Encrypt returns base64 ciphertext and the key identifier it needs.
func (c *Cipher) Encrypt(bookingID, passengerID, idType, plaintext string) (string, string, error) {
	if plaintext == "" {
		return "", "", ErrEmptyPlaintext
	}
	nonce := make([]byte, nonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return "", "", fmt.Errorf("read identity nonce: %w", err)
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), aad(bookingID, passengerID, idType))
	return base64.RawStdEncoding.EncodeToString(sealed), c.keyID, nil
}

// Decrypt returns the plaintext of a value written by Encrypt. Any key,
// key-identifier or authentication failure is reported as ErrInvalidCipher.
func (c *Cipher) Decrypt(bookingID, passengerID, idType, ciphertext, keyID string) (string, error) {
	if keyID != c.keyID {
		return "", ErrUnknownKeyID
	}
	sealed, err := base64.RawStdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", ErrInvalidCipher
	}
	if len(sealed) < nonceSize+c.aead.Overhead() {
		return "", ErrInvalidCipher
	}
	nonce, body := sealed[:nonceSize], sealed[nonceSize:]
	plaintext, err := c.aead.Open(nil, nonce, body, aad(bookingID, passengerID, idType))
	if err != nil {
		return "", ErrInvalidCipher
	}
	return string(plaintext), nil
}

func decodeKey(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, ErrInvalidKey
	}
	key, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		key, err = base64.RawStdEncoding.DecodeString(value)
	}
	if err != nil || len(key) != keySize {
		return nil, ErrInvalidKey
	}
	return key, nil
}

func aad(bookingID, passengerID, idType string) []byte {
	value := make([]byte, 0, len(version)+len(bookingID)+len(passengerID)+len(idType)+4)
	value = append(value, version...)
	for _, part := range []string{bookingID, passengerID, idType} {
		value = append(value, 0)
		value = append(value, part...)
	}
	return value
}
