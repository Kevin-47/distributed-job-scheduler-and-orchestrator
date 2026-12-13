package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
)

var (
	// ErrInvalidKey indicates the master key is not a valid 32-byte AES-256 key.
	ErrInvalidKey = errors.New("invalid encryption key")
	// ErrInvalidSecretName indicates an invalid environment variable secret name.
	ErrInvalidSecretName = errors.New("invalid secret name")
	// ErrDecryptFailed indicates ciphertext authentication or decoding failed.
	ErrDecryptFailed = errors.New("secret decryption failed")
)

var secretNamePattern = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

// Sealer encrypts and authenticates runtime environment secrets using
// AES-256-GCM bound to workspace and workflow associated data.
type Sealer struct {
	aead cipher.AEAD
}

// NewSealer constructs a Sealer from a 32-byte AES-256 key.
func NewSealer(key []byte) (*Sealer, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: expected 32 bytes, got %d", ErrInvalidKey, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidKey, err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidKey, err)
	}
	return &Sealer{aead: aead}, nil
}

// ValidateSecretName checks that name is a valid POSIX/container env var key.
func ValidateSecretName(name string) error {
	if !secretNamePattern.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrInvalidSecretName, name)
	}
	return nil
}

// Seal encrypts plaintext and binds it to workspaceID and workflowID via AAD.
func (s *Sealer) Seal(workspaceID, workflowID, plaintext string) (string, error) {
	if s == nil || s.aead == nil {
		return "", ErrInvalidKey
	}

	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	aad := buildAAD(workspaceID, workflowID)
	sealed := s.aead.Seal(nonce, nonce, []byte(plaintext), aad)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// Open decrypts encoded and verifies it belongs to workspaceID and workflowID.
func (s *Sealer) Open(workspaceID, workflowID, encoded string) (string, error) {
	if s == nil || s.aead == nil {
		return "", ErrInvalidKey
	}

	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrDecryptFailed, err)
	}

	nonceSize := s.aead.NonceSize()
	if len(raw) < nonceSize {
		return "", fmt.Errorf("%w: ciphertext too short", ErrDecryptFailed)
	}

	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]
	aad := buildAAD(workspaceID, workflowID)
	plaintext, err := s.aead.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrDecryptFailed, err)
	}
	return string(plaintext), nil
}

func buildAAD(workspaceID, workflowID string) []byte {
	return []byte(workspaceID + "\x00" + workflowID)
}
