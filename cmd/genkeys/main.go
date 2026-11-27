// Command genkeys prints a fresh ES256 (P-256) signing keypair for config.
//
// Usage:
//
//	go run ./cmd/genkeys
//
// Output: a PKCS#8 PEM private key (for config file use), the same key as
// single-line base64 (for the JWT_PRIVATE_KEY environment variable), and the
// derived key ID + public JWK for reference.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/geekgonecrazy/training-log/core/auth"
)

func main() {
	ks, err := auth.GenerateKeySet()
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate: %v\n", err)
		os.Exit(1)
	}
	pem, err := ks.MarshalPEM()
	if err != nil {
		fmt.Fprintf(os.Stderr, "encode: %v\n", err)
		os.Exit(1)
	}
	b64, err := ks.MarshalBase64()
	if err != nil {
		fmt.Fprintf(os.Stderr, "encode: %v\n", err)
		os.Exit(1)
	}

	jwk := ks.PublicJWK()
	jwkJSON, _ := json.MarshalIndent(struct {
		Keys []auth.JWK `json:"keys"`
	}{[]auth.JWK{jwk}}, "", "  ")

	fmt.Print(pem)
	fmt.Printf("\nenv form (single line, for JWT_PRIVATE_KEY):\nJWT_PRIVATE_KEY=%s\n", b64)
	fmt.Printf("\nkid: %s\n", ks.KID)
	fmt.Printf("public JWK (informational; served at /.well-known/jwks.json):\n%s\n", jwkJSON)
}
