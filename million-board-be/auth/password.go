package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strconv"
	"strings"
	"unicode/utf16"

	"golang.org/x/crypto/bcrypt"
)

func hashPassword(password string) (string, error) {
	hashSlots <- struct{}{}
	defer func() { <-hashSlots }()
	hash, err := bcrypt.GenerateFromPassword(bcryptInput(password), bcrypt.DefaultCost)
	return string(hash), err
}

// checkPassword tells if the password is correct, and if its stored hash is a legacy one
// that should be replaced.
func checkPassword(storedHash string, password string) (correct bool, legacy bool) {
	if strings.HasPrefix(storedHash, "$2") {
		hashSlots <- struct{}{}
		defer func() { <-hashSlots }()
		return bcrypt.CompareHashAndPassword([]byte(storedHash), bcryptInput(password)) == nil, false
	}
	return subtle.ConstantTimeCompare([]byte(storedHash), []byte(legacyHash(password))) == 1, true
}

// bcrypt refuses more than 72 bytes, which is only 36 arabic letters
func bcryptInput(password string) []byte {
	sum := sha256.Sum256([]byte(password))
	return []byte(base64.StdEncoding.EncodeToString(sum[:]))
}

// legacyHash is the hash that clients used to send instead of the password. It's only
// here to let the players who registered with it login once more.
func legacyHash(password string) string {
	hash := uint32(5381)
	for _, char := range utf16.Encode([]rune(password)) {
		hash = hash*33 + uint32(char)
	}
	return strconv.FormatUint(uint64(hash), 16)
}
