/*
eccCrypto.go
v0.1.0
12/15/23

This file defines an interface for eliptic curve operations
*/
package crypto

import (
	"crypto/sha256"
	"encoding/hex"
)

// Ed25519Crypto implements ECCCrypto using the Ed25519 curve.
type Ed25519Crypto struct{}

// ECCCrypto is an interface for elliptic curve cryptography operations.
type ECCCrypto interface {
	GenerateKeyPair() (publicKey, privateKey []byte, err error)
	Sign(privateKey, message []byte) (signature []byte, err error)
	Verify(publicKey, message, signature []byte) bool
}

func HashSha256(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}
