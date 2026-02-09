package proveme

import (
	"testing"
)

func TestGenerateSeed(t *testing.T) {
	seed1, err := GenerateSeed()
	if err != nil {
		t.Fatalf("Failed to generate seed 1: %v", err)
	}
	seed2, err := GenerateSeed()
	if err != nil {
		t.Fatalf("Failed to generate seed 2: %v", err)
	}

	if len(seed1) != 64 {
		t.Errorf("Expected seed length 64, got %d", len(seed1))
	}

	if seed1 == seed2 {
		t.Error("Generated seeds should be unique")
	}
}

func TestHashSeed(t *testing.T) {
	seed := "test_seed"
	hash1 := HashSeed(seed)
	hash2 := HashSeed(seed)

	if hash1 != hash2 {
		t.Error("Hashing same seed should produce same result")
	}

	if len(hash1) != 64 {
		t.Errorf("Expected SHA256 hex length 64, got %d", len(hash1))
	}
}

func TestRoll(t *testing.T) {
	serverSeed := "server_seed_123"
	clientSeed := "client_seed_456"
	nonce := uint64(1)
	min, max := 1, 100

	// Test determinism
	res1, err := Roll(serverSeed, clientSeed, nonce, min, max)
	if err != nil {
		t.Fatalf("Roll 1 failed: %v", err)
	}
	res2, err := Roll(serverSeed, clientSeed, nonce, min, max)
	if err != nil {
		t.Fatalf("Roll 2 failed: %v", err)
	}

	if res1 != res2 {
		t.Errorf("Rolls with same input should be identical, got %d and %d", res1, res2)
	}

	// Test nonce influence
	res3, _ := Roll(serverSeed, clientSeed, nonce+1, min, max)
	if res1 == res3 {
		t.Error("Rolls with different nonces should (likely) be different")
	}

	// Test range
	for i := uint64(0); i < 1000; i++ {
		r, _ := Roll(serverSeed, clientSeed, i, 1, 6) // Dice roll
		if r < 1 || r > 6 {
			t.Errorf("Roll result %d out of range [1, 6]", r)
		}
	}
}

func TestVerify(t *testing.T) {
	serverSeed := "secret"
	clientSeed := "user_input"
	nonce := uint64(42)
	min, max := 0, 1

	result, err := Verify(serverSeed, clientSeed, nonce, min, max)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}

	expectedHash := HashSeed(serverSeed)
	if result.ServerHash != expectedHash {
		t.Errorf("Verify returned wrong server hash")
	}

	// Re-verify manually
	manualRoll, _ := Roll(serverSeed, clientSeed, nonce, min, max)
	if result.Roll != manualRoll {
		t.Errorf("Verify roll result mismatch")
	}
}
