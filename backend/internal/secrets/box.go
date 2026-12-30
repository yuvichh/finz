package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Box encrypts broker credentials at rest with AES-256-GCM.
type Box struct {
	gcm cipher.AEAD
}

func New(key []byte) (*Box, error) {
	if len(key) != 32 {
		sum := sha256.Sum256(key)
		key = sum[:]
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{gcm: gcm}, nil
}

func LoadOrCreate(dir string) (*Box, error) {
	return Load(dir, false)
}

// Load returns the broker-secret box. When requireEnv is true, FINZ_SECRET_KEY
// must be set and no key file is created.
func Load(dir string, requireEnv bool) (*Box, error) {
	if env := strings.TrimSpace(os.Getenv("FINZ_SECRET_KEY")); env != "" {
		raw, err := decodeKey(env)
		if err != nil {
			return nil, err
		}
		return New(raw)
	}
	if requireEnv {
		return nil, fmt.Errorf("FINZ_SECRET_KEY is required")
	}
	if dir == "" {
		dir = "data"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "secret_key")
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) > 0 {
		raw, err := decodeKey(strings.TrimSpace(string(b)))
		if err != nil {
			return nil, err
		}
		return New(raw)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(hex.EncodeToString(raw)+"\n"), 0o600); err != nil {
		return nil, err
	}
	return New(raw)
}

func decodeKey(s string) ([]byte, error) {
	if b, err := hex.DecodeString(s); err == nil && (len(b) == 16 || len(b) == 24 || len(b) == 32) {
		return b, nil
	}
	if s == "" {
		return nil, fmt.Errorf("empty secret key")
	}
	sum := sha256.Sum256([]byte(s))
	return sum[:], nil
}

func (b *Box) Seal(plain []byte) ([]byte, error) {
	nonce := make([]byte, b.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return b.gcm.Seal(nonce, nonce, plain, nil), nil
}

func (b *Box) Open(ciphertext []byte) ([]byte, error) {
	ns := b.gcm.NonceSize()
	if len(ciphertext) < ns {
		return nil, fmt.Errorf("ciphertext too short")
	}
	return b.gcm.Open(nil, ciphertext[:ns], ciphertext[ns:], nil)
}
