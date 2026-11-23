package utils

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/dgrijalva/jwt-go"
)

const defaultJWTIssuer = "goledger"

func JWTIssuer() string {
	iss := GetEnvProperty("JWT_ISSUER", nil)
	if iss == "" {
		return defaultJWTIssuer
	}
	return iss
}

func JWTSecret() []byte {
	key := GetEnvProperty("JWT_SIGN_KEY", nil)
	if key == "" {
		return []byte("goledger-dev-secret")
	}
	data, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(data) == 0 {
		return []byte(key)
	}
	return data
}

func JWTExpiry() time.Duration {
	hours := GetEnvProperty("JWT_EXPIRE_HOURS", nil)
	if hours == "" {
		return 24 * time.Hour
	}
	n, err := time.ParseDuration(hours + "h")
	if err != nil {
		return 24 * time.Hour
	}
	return n
}

func SignAccessToken(username, role, displayName string) (tokenString string, expiresAt int64, err error) {
	exp := time.Now().Add(JWTExpiry())
	claims := jwt.MapClaims{
		"sub":                username,
		"name":               username,
		"preferred_username": username,
		"display_name":       displayName,
		"role":               role,
		"iss":                JWTIssuer(),
		"iat":                time.Now().Unix(),
		"exp":                exp.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(JWTSecret())
	if err != nil {
		return "", 0, fmt.Errorf("sign jwt: %w", err)
	}
	return signed, exp.Unix(), nil
}

func LocalJWTKey(token *jwt.Token) (interface{}, error) {
	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
	}
	return JWTSecret(), nil
}
