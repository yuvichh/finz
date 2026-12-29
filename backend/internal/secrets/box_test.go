package secrets

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	box, err := New([]byte("finz-test-secret-key-32-bytes!!"))
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte(`{"api_secret":"never-log-me"}`)
	sealed, err := box.Seal(plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("never-log-me")) {
		t.Fatal("plaintext leaked into ciphertext")
	}
	got, err := box.Open(sealed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("got %s", got)
	}
}

func TestLoadRequiresEnvKey(t *testing.T) {
	t.Setenv("FINZ_SECRET_KEY", "")
	if _, err := Load(t.TempDir(), true); err == nil {
		t.Fatal("expected missing FINZ_SECRET_KEY error")
	}
}

func TestLoadOrCreatePersists(t *testing.T) {
	dir := t.TempDir()
	a, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := a.Seal([]byte("token"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := b.Open(sealed)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "token" {
		t.Fatalf("got %s", got)
	}
	if _, err := filepath.Abs(dir); err != nil {
		t.Fatal(err)
	}
}
