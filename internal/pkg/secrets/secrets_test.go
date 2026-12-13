package secrets_test

import (
	"errors"
	"testing"

	"github.com/hitesh22rana/chronoverse/internal/pkg/secrets"
)

func TestSealerRoundTripAndCrossTenantRejection(t *testing.T) {
	t.Parallel()

	key := []byte("0123456789abcdef0123456789abcdef")
	sealer, err := secrets.NewSealer(key)
	if err != nil {
		t.Fatalf("NewSealer() err = %v", err)
	}

	sealed, err := sealer.Seal("ws-1", "wf-1", "db-password-123")
	if err != nil {
		t.Fatalf("Seal() err = %v", err)
	}

	got, err := sealer.Open("ws-1", "wf-1", sealed)
	if err != nil {
		t.Fatalf("Open(valid) err = %v", err)
	}
	if got != "db-password-123" {
		t.Fatalf("Open() = %q, want %q", got, "db-password-123")
	}

	if _, err := sealer.Open("ws-2", "wf-1", sealed); !errors.Is(err, secrets.ErrDecryptFailed) {
		t.Fatalf("Open(wrong workspace) err = %v, want ErrDecryptFailed", err)
	}

	if _, err := sealer.Open("ws-1", "wf-2", sealed); !errors.Is(err, secrets.ErrDecryptFailed) {
		t.Fatalf("Open(wrong workflow) err = %v, want ErrDecryptFailed", err)
	}
}

func TestValidateSecretNameAndKey(t *testing.T) {
	t.Parallel()

	if _, err := secrets.NewSealer([]byte("short")); !errors.Is(err, secrets.ErrInvalidKey) {
		t.Fatalf("NewSealer(short) err = %v, want ErrInvalidKey", err)
	}

	if err := secrets.ValidateSecretName("DATABASE_URL"); err != nil {
		t.Fatalf("ValidateSecretName(valid) err = %v", err)
	}
	if err := secrets.ValidateSecretName("bad-name"); !errors.Is(err, secrets.ErrInvalidSecretName) {
		t.Fatalf("ValidateSecretName(bad-name) err = %v, want ErrInvalidSecretName", err)
	}
}
