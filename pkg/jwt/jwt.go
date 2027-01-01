package jwt

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"github.com/golang-jwt/jwt/v4"
)

// Claims holds only the identity. The role is read from the database on every request,
// so a change of role works at once.
type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

var (
	ErrInvalidToken = errors.New("token invalid")
	ErrExpiredToken = errors.New("token expired")
)

// secretKey returns an error instead of falling back to an empty, guessable key.
// main checks JWT_KEY at startup, so this only fails when that check is skipped.
func secretKey() ([]byte, error) {
	key := os.Getenv("JWT_KEY")
	if key == "" {
		return nil, errors.New("JWT_KEY is not set")
	}
	return []byte(key), nil
}

func GenerateToken(username string) (string, error) {
	// JWT_EXP is in minutes.
	duration, _ := strconv.Atoi(os.Getenv("JWT_EXP"))
	if duration == 0 {
		logger.Log.Warn("JWT expired duration not found")
		duration = 5
	}

	expDuration := time.Duration(duration) * time.Minute

	claims := Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	key, err := secretKey()
	if err != nil {
		return "", err
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
}

func ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return secretKey()
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
