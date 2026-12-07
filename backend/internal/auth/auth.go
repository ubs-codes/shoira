package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	pbkdf2Iterations = 12000
	saltBytes        = 16
)

type Claims struct {
	UserID int64  `json:"uid"`
	Role   string `json:"role"`
	Age    int    `json:"age"`
	Exp    int64  `json:"exp"`
}

// HashPassword hashes a plaintext password using PBKDF2-HMAC-SHA256 with a random salt.
func HashPassword(password string) (string, error) {
	if len(password) < 4 {
		return "", errors.New("parol kamida 4 ta belgidan iborat bo'lishi kerak")
	}
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	dk := pbkdf2SHA256([]byte(password), salt, pbkdf2Iterations, 32)
	return fmt.Sprintf("pbkdf2_sha256$%d$%s$%s",
		pbkdf2Iterations,
		hex.EncodeToString(salt),
		hex.EncodeToString(dk),
	), nil
}

// VerifyPassword verifies a plaintext password against a stored PBKDF2-HMAC-SHA256 hash.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2_sha256" {
		return false
	}
	var iter int
	if _, err := fmt.Sscanf(parts[1], "%d", &iter); err != nil || iter <= 0 {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(parts[3])
	if err != nil {
		return false
	}
	actual := pbkdf2SHA256([]byte(password), salt, iter, len(expected))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func pbkdf2SHA256(password, salt []byte, iterations, keyLen int) []byte {
	prf := func(key, data []byte) []byte {
		mac := hmac.New(sha256.New, key)
		mac.Write(data)
		return mac.Sum(nil)
	}

	hashLen := 32
	numBlocks := (keyLen + hashLen - 1) / hashLen
	var dk []byte
	for block := 1; block <= numBlocks; block++ {
		uInput := make([]byte, len(salt)+4)
		copy(uInput, salt)
		uInput[len(salt)] = byte(block >> 24)
		uInput[len(salt)+1] = byte(block >> 16)
		uInput[len(salt)+2] = byte(block >> 8)
		uInput[len(salt)+3] = byte(block)

		u := prf(password, uInput)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 2; i <= iterations; i++ {
			u = prf(password, u)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

// GenerateToken creates a signed HS256 JWT token valid for ttl.
func GenerateToken(secret string, userID int64, role string, age int, ttl time.Duration) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims := Claims{
		UserID: userID,
		Role:   role,
		Age:    age,
		Exp:    time.Now().Add(ttl).Unix(),
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := header + "." + payload
	sig := signHS256(signingInput, secret)
	return signingInput + "." + sig, nil
}

// ParseToken validates an HS256 JWT token and returns its Claims.
func ParseToken(secret, tokenStr string) (*Claims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, errors.New("noto'g'ri token formati")
	}
	signingInput := parts[0] + "." + parts[1]
	expectedSig := signHS256(signingInput, secret)
	if subtle.ConstantTimeCompare([]byte(parts[2]), []byte(expectedSig)) != 1 {
		return nil, errors.New("token imzosi yaroqsiz")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("token ma'lumotlari buzilgan")
	}
	var claims Claims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, err
	}
	if time.Now().Unix() > claims.Exp {
		return nil, errors.New("token muddati tugagan")
	}
	return &claims, nil
}

func signHS256(input, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(input))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
