package security

import (
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/kev1nandreas/go-rest-api-template/env"
)

func GenerateToken(username string) (string, error) {
	claims := &jwt.StandardClaims{
		ExpiresAt: time.Now().Add(12 * time.Hour).Unix(),
		Issuer:    username,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	jwtKey := []byte(env.GetEnvString("JWT_SECRET_KEY", "development-secret"))

	return token.SignedString(jwtKey)
}
