package identitycrypto

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func testKey(t *testing.T) (string, string) {
	t.Helper()
	key := make([]byte, keySize)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("random key: %v", err)
	}
	return base64.StdEncoding.EncodeToString(key), "test-v1"
}

func newCipher(t *testing.T) *Cipher {
	t.Helper()
	return newCipherWithID(t, "test-v1")
}

func newCipherWithID(t *testing.T, keyID string) *Cipher {
	t.Helper()
	key, _ := testKey(t)
	cipher, err := New(key, keyID)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return cipher
}

func TestRoundTripBindsCiphertext(t *testing.T) {
	cipher := newCipher(t)
	for _, idType := range []string{"PASSPORT", "PAN_CARD", "AADHAAR"} {
		t.Run(idType, func(t *testing.T) {
			encrypted, keyID, err := cipher.Encrypt("booking-1", "passenger-1", idType, "P1234567")
			if err != nil {
				t.Fatalf("Encrypt() error = %v", err)
			}
			if keyID != cipher.KeyID() {
				t.Fatalf("key id = %q, want %q", keyID, cipher.KeyID())
			}
			if strings.Contains(encrypted, "P1234567") {
				t.Fatal("ciphertext contains the plaintext")
			}
			value, err := cipher.Decrypt("booking-1", "passenger-1", idType, encrypted, keyID)
			if err != nil || value != "P1234567" {
				t.Fatalf("Decrypt() = %q, %v", value, err)
			}
		})
	}
}

func TestEncryptUsesFreshNonce(t *testing.T) {
	cipher := newCipher(t)
	first, _, err := cipher.Encrypt("booking-1", "passenger-1", "PASSPORT", "P1234567")
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := cipher.Encrypt("booking-1", "passenger-1", "PASSPORT", "P1234567")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("two encryptions reused a nonce")
	}
}

func TestDecryptFailsClosed(t *testing.T) {
	cipher := newCipher(t)
	encrypted, keyID, err := cipher.Encrypt("booking-1", "passenger-1", "PASSPORT", "P1234567")
	if err != nil {
		t.Fatal(err)
	}
	other := newCipherWithID(t, "test-v2")
	otherCiphertext, otherKeyID, err := other.Encrypt("booking-1", "passenger-1", "PASSPORT", "P1234567")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := other.Decrypt("booking-1", "passenger-1", "PASSPORT", encrypted, keyID); !errors.Is(err, ErrUnknownKeyID) {
		t.Fatalf("wrong cipher/key id error = %v, want ErrUnknownKeyID", err)
	}
	if _, err := cipher.Decrypt("booking-1", "passenger-1", "PASSPORT", otherCiphertext, otherKeyID); !errors.Is(err, ErrUnknownKeyID) {
		t.Fatalf("foreign key id error = %v, want ErrUnknownKeyID", err)
	}

	tests := map[string]string{
		"wrong booking":   "",
		"wrong passenger": "",
		"wrong id type":   "",
	}
	for name := range tests {
		var err error
		switch name {
		case "wrong booking":
			_, err = cipher.Decrypt("booking-2", "passenger-1", "PASSPORT", encrypted, keyID)
		case "wrong passenger":
			_, err = cipher.Decrypt("booking-1", "passenger-2", "PASSPORT", encrypted, keyID)
		case "wrong id type":
			_, err = cipher.Decrypt("booking-1", "passenger-1", "PAN_CARD", encrypted, keyID)
		}
		if !errors.Is(err, ErrInvalidCipher) {
			t.Fatalf("%s error = %v, want ErrInvalidCipher", name, err)
		}
	}

	tampered := []byte(encrypted)
	if tampered[len(tampered)-1] == 'A' {
		tampered[len(tampered)-1] = 'B'
	} else {
		tampered[len(tampered)-1] = 'A'
	}
	if _, err := cipher.Decrypt("booking-1", "passenger-1", "PASSPORT", string(tampered), keyID); !errors.Is(err, ErrInvalidCipher) {
		t.Fatalf("tampered error = %v, want ErrInvalidCipher", err)
	}
	for _, invalid := range []string{"", "!!!", base64.RawStdEncoding.EncodeToString([]byte("short"))} {
		if _, err := cipher.Decrypt("booking-1", "passenger-1", "PASSPORT", invalid, keyID); !errors.Is(err, ErrInvalidCipher) {
			t.Fatalf("invalid ciphertext %q error = %v, want ErrInvalidCipher", invalid, err)
		}
	}
}

func TestNewRejectsBadKeys(t *testing.T) {
	valid, _ := testKey(t)
	short := base64.StdEncoding.EncodeToString([]byte("too short"))
	for _, test := range []struct {
		name  string
		key   string
		keyID string
		want  error
	}{
		{name: "missing key", key: "", keyID: "v1", want: ErrInvalidKey},
		{name: "not base64", key: "not base64!", keyID: "v1", want: ErrInvalidKey},
		{name: "short key", key: short, keyID: "v1", want: ErrInvalidKey},
		{name: "missing key id", key: valid, keyID: " ", want: ErrMissingKeyID},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := New(test.key, test.keyID); !errors.Is(err, test.want) {
				t.Fatalf("New() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestEncryptRejectsEmptyValue(t *testing.T) {
	if _, _, err := newCipher(t).Encrypt("booking-1", "passenger-1", "PASSPORT", ""); !errors.Is(err, ErrEmptyPlaintext) {
		t.Fatalf("Encrypt(\"\") error = %v, want ErrEmptyPlaintext", err)
	}
}

func TestAADDoesNotCollide(t *testing.T) {
	if bytes.Equal(aad("a", "bc", "PASSPORT"), aad("ab", "c", "PASSPORT")) {
		t.Fatal("length-unaware AAD collided")
	}
}
