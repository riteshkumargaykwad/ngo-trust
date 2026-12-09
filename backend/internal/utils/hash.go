package utils

import (
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// MaxPasswordBytes is bcrypt's hard input limit. Longer passwords are rejected, not truncated.
const MaxPasswordBytes = 72

// BcryptCost is the work factor (NFR-S1: 12). Tests lower it to stay fast; main sets it from config.
var BcryptCost = 12

// HashPassword returns the bcrypt hash of a password. Plain passwords are never stored (FR-1.4).
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// CheckPassword reports whether password matches the bcrypt hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

var (
	dummyOnce sync.Once
	dummyHash string
)

// BurnPasswordCheck performs a bcrypt comparison that always fails. Login calls it for
// unknown emails so response time does not reveal whether an account exists.
func BurnPasswordCheck(password string) {
	dummyOnce.Do(func() { dummyHash, _ = HashPassword("not-a-real-password") })
	_ = CheckPassword(dummyHash, password)
}
