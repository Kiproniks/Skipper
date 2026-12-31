package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory      uint32 = 64 * 1024
	iterations  uint32 = 3
	parallelism uint8  = 4
	saltLength         = 16
	keyLength   uint32 = 32
)

const (
	maxHashStringLength         = 256
	maxVerifyMemory      uint32 = 64 * 1024
	maxVerifyIterations  uint32 = 3
	maxVerifyParallelism uint8  = 4
)

type Argon2 struct{}

func NewArgon2() *Argon2 {
	return &Argon2{}
}

func (a *Argon2) Hash(password string) (string, error) {
	salt := make([]byte, saltLength)

	_, err := rand.Read(salt)
	if err != nil {
		return "", fmt.Errorf("generate password salt error: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)

	encoding := base64.RawStdEncoding

	encodedHash := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		iterations,
		parallelism,
		encoding.EncodeToString(salt),
		encoding.EncodeToString(hash),
	)

	return encodedHash, nil
}

func (a *Argon2) Verify(password string, hashPassword string) (bool, error) {
	if len(hashPassword) > maxHashStringLength {
		return false, errors.New("password hash is too long")
	}

	hashParts := strings.Split(hashPassword, "$")
	if len(hashParts) != 6 ||
		hashParts[0] != "" ||
		hashParts[1] != "argon2id" {
		return false, errors.New("invalid password hash")
	}

	var version int
	_, err := fmt.Sscanf(hashParts[2], "v=%d", &version)
	if err != nil {
		return false, fmt.Errorf("scan version error: %w", err)
	}
	if version != argon2.Version {
		return false, errors.New("unsupported password hash version")
	}

	var mem, iter uint32
	var parallel uint8
	n, err := fmt.Sscanf(
		hashParts[3],
		"m=%d,t=%d,p=%d",
		&mem, &iter, &parallel,
	)
	if err != nil || n != 3 {
		return false, errors.New("invalid password hash parameters")
	}

	if hashParts[3] != fmt.Sprintf(
		"m=%d,t=%d,p=%d", mem, iter, parallel,
	) {
		return false, errors.New("invalid password hash parameters")
	}

	if parallel < 1 || parallel > maxVerifyParallelism ||
		iter < 1 || iter > maxVerifyIterations ||
		mem < 8*uint32(parallel) || mem > maxVerifyMemory {
		return false, errors.New("password hash parameters out of range")
	}

	salt, err := base64.RawStdEncoding.DecodeString(hashParts[4])
	if err != nil {
		return false, fmt.Errorf("salt decode error: %w", err)
	}
	if len(salt) != saltLength {
		return false, errors.New("invalid password salt length")
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(hashParts[5])
	if err != nil {
		return false, fmt.Errorf("hash decode error: %w", err)
	}
	if len(expectedHash) != int(keyLength) {
		return false, errors.New("invalid password hash length")
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		iter,
		mem,
		parallel,
		uint32(len(expectedHash)),
	)

	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
