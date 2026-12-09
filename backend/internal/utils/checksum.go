package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// SHA256Hex returns the lowercase hex SHA-256 of data (used for file integrity and token hashes).
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// HashToken returns the SHA-256 hex of an opaque token. Only this hash is stored in the database.
func HashToken(raw string) string { return SHA256Hex([]byte(raw)) }

// NewOpaqueToken creates a 256-bit random token and its hash. Give the raw token to the
// client once; store only the hash.
func NewOpaqueToken() (raw, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, HashToken(raw), nil
}
