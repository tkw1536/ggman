//spellchecker:words ggman
package ggman_test

//spellchecker:words encoding testing ggman
import (
	"encoding/hex"
	"testing"

	"go.tkw01536.de/ggman"
)

func TestBuildHash(t *testing.T) {
	t.Parallel()

	hash1, err := ggman.BuildHash()
	if err != nil {
		t.Fatalf("BuildHash() error = %v", err)
	}
	if len(hash1) != 64 {
		t.Errorf("len(BuildHash()) = %d, want 64", len(hash1))
	}
	if _, err := hex.DecodeString(hash1); err != nil {
		t.Errorf("BuildHash() = %q is not valid hex: %v", hash1, err)
	}

	hash2, err := ggman.BuildHash()
	if err != nil {
		t.Fatalf("second BuildHash() error = %v", err)
	}
	if hash1 != hash2 {
		t.Errorf("BuildHash() not deterministic: %q != %q", hash1, hash2)
	}
}
