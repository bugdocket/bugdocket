package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

const (
	secretKeyMinLen = 32
	secretBlobV1    = "v1:"
	secretHKDFInfo  = "bugdocket-secrets-v1"
)

// SecretBox AES-GCM-encrypts recoverable secrets (Slack, Linear, ingest DSN).
type SecretBox struct {
	gcm cipher.AEAD
}

// ResolveSecretKey requires SECRET_KEY (at least 32 characters). make dev
// writes one to .local/secret_key when the env is unset.
func ResolveSecretKey() (string, error) {
	raw := strings.TrimSpace(os.Getenv("SECRET_KEY"))
	if raw == "" {
		return "", fmt.Errorf("SECRET_KEY is required")
	}
	if len(raw) < secretKeyMinLen {
		return "", fmt.Errorf("SECRET_KEY must be at least %d characters", secretKeyMinLen)
	}
	return raw, nil
}

func NewSecretBox(secret string) (*SecretBox, error) {
	secret = strings.TrimSpace(secret)
	if len(secret) < secretKeyMinLen {
		return nil, fmt.Errorf("SECRET_KEY must be at least %d characters", secretKeyMinLen)
	}
	key, err := hkdf.Key(sha256.New, []byte(secret), nil, secretHKDFInfo, 32)
	if err != nil {
		return nil, fmt.Errorf("SECRET_KEY: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("SECRET_KEY: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("SECRET_KEY: %w", err)
	}
	return &SecretBox{gcm: gcm}, nil
}

func (b *SecretBox) Seal(plain string) (string, error) {
	nonce := make([]byte, b.gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := b.gcm.Seal(nonce, nonce, []byte(plain), nil)
	return secretBlobV1 + base64.RawURLEncoding.EncodeToString(out), nil
}

func (b *SecretBox) Open(blob string) (string, error) {
	if !strings.HasPrefix(blob, secretBlobV1) {
		return "", fmt.Errorf("secret blob: unknown version")
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(blob, secretBlobV1))
	if err != nil {
		return "", fmt.Errorf("secret blob: %w", err)
	}
	ns := b.gcm.NonceSize()
	if len(raw) < ns {
		return "", fmt.Errorf("secret blob: truncated")
	}
	plain, err := b.gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", fmt.Errorf("secret blob: %w", err)
	}
	return string(plain), nil
}

func (s *Store) sealSecret(plain string) (string, error) {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return "", nil
	}
	return s.secrets.Seal(plain)
}

func (s *Store) sealSecretArg(plain *string) (any, error) {
	if plain == nil || strings.TrimSpace(*plain) == "" {
		return nil, nil
	}
	ct, err := s.sealSecret(*plain)
	if err != nil {
		return nil, err
	}
	return ct, nil
}

func (s *Store) openSecret(blob string) (string, error) {
	if blob == "" {
		return "", nil
	}
	return s.secrets.Open(blob)
}

func (s *Store) openSecretPtr(blob *string) (*string, error) {
	if blob == nil || *blob == "" {
		return nil, nil
	}
	pt, err := s.openSecret(*blob)
	if err != nil {
		return nil, err
	}
	return &pt, nil
}
