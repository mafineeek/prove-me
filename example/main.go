package main

import (
	"fmt"
	"log"

	proveme "github.com/mafineeeek/prove-me"
)

func main() {
	fmt.Println("--- Provably Fair RNG Demo ---")

	// 1. Server generates a seed and shows its hash to the user
	serverSeed, err := proveme.GenerateSeed()
	if err != nil {
		log.Fatal(err)
	}
	serverHash := proveme.HashSeed(serverSeed)

	fmt.Printf("1. Server Seed (Secret): %s\n", serverSeed)
	fmt.Printf("2. Server Hash (Public): %s\n", serverHash)

	// 2. Client provides their own seed (e.g. from user input or browser RNG)
	clientSeed := "user-random-string-123"
	nonce := uint64(0)
	fmt.Printf("3. Client Seed: %s\n", clientSeed)
	fmt.Printf("4. Nonce: %d\n", nonce)

	// 3. Perform a roll (e.g. a dice roll 1-6)
	result, err := proveme.Roll(serverSeed, clientSeed, nonce, 1, 6)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("5. Roll Result: %d\n", result)

	fmt.Println("\n--- Verification ---")

	// 4. After the bet, the server reveals the serverSeed.
	// The client can now verify the result.
	verification, err := proveme.Verify(serverSeed, clientSeed, nonce, 1, 6)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Recalculated Roll: %d\n", verification.Roll)
	fmt.Printf("Matches revealed Hash: %v\n", verification.ServerHash == serverHash)

	if verification.Roll == result && verification.ServerHash == serverHash {
		fmt.Println("Result is PROVABLY FAIR ✅")
	} else {
		fmt.Println("Verification FAILED ❌")
	}
}
