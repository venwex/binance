package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

func HashToken(token string) string { // for hashing auth token from service to service
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func ValidateToken(incomingToken, storedHash string) bool { // for validation incoming auth token
	hash := HashToken(incomingToken)
	return subtle.ConstantTimeCompare([]byte(hash), []byte(storedHash)) == 1
}
