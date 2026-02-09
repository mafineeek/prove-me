package proveme

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"math/big"
)

// GenerateSeed creates a cryptographically secure random hex string.
// Default length is 64 characters (32 bytes).
func GenerateSeed() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashSeed returns the SHA256 hash of a seed string.
// Used for showing the hashed server seed to the user before the roll.
func HashSeed(seed string) string {
	h := sha256.New()
	h.Write([]byte(seed))
	return hex.EncodeToString(h.Sum(nil))
}

// Roll generates a deterministic result based on serverSeed, clientSeed, and nonce.
// It uses HMAC-SHA512 to ensure the result cannot be manipulated or predicted.
// Result is within [min, max] inclusive.
func Roll(serverSeed, clientSeed string, nonce uint64, min, max int) (int, error) {
	if min > max {
		return 0, fmt.Errorf("min cannot be greater than max")
	}

	// Combine client seed and nonce
	combinedClientSeed := fmt.Sprintf("%s:%d", clientSeed, nonce)

	// Create HMAC-SHA512
	h := hmac.New(sha512.New, []byte(serverSeed))
	h.Write([]byte(combinedClientSeed))
	hash := h.Sum(nil)

	// Use the first 8 bytes of the hash to create a large number
	// This provides 2^64 possible values, ensuring high precision.
	val := new(big.Int).SetBytes(hash[:8])
	
	// Range size
	rangeSize := big.NewInt(int64(max - min + 1))
	
	// Result = (val % rangeSize) + min
	result := new(big.Int).Mod(val, rangeSize)
	return int(result.Int64()) + min, nil
}

// Result represents the outcome of a roll and the data needed to verify it.
type Result struct {
	Roll       int    `json:"roll"`
	ServerHash string `json:"server_hash"`
}

// Verify recalculates the roll and returns the Result for auditing.
func Verify(serverSeed, clientSeed string, nonce uint64, min, max int) (Result, error) {
	roll, err := Roll(serverSeed, clientSeed, nonce, min, max)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Roll:       roll,
		ServerHash: HashSeed(serverSeed),
	}, nil
}
