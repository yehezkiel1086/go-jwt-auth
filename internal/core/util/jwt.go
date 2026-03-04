package util

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/yehezkiel1086/go-jwt-auth/internal/adapter/config"
	"github.com/yehezkiel1086/go-jwt-auth/internal/core/domain"
)

func GenerateToken(tokenType string, user *domain.User, conf *config.JWT) (string, error) {
	var signingKey []byte
	var duration time.Duration

	switch tokenType {
	case "access":
		signingKey = []byte(conf.AccessTokenSecret)
		d, _ := strconv.Atoi(conf.AccessTokenDuration)
		duration = time.Duration(d) * time.Minute
	case "refresh":
		signingKey = []byte(conf.RefreshTokenSecret)
		d, _ := strconv.Atoi(conf.RefreshTokenDuration)
		duration = time.Duration(d) * time.Hour * 24
	default:
		return "", fmt.Errorf("invalid token type: %s", tokenType)
	}

	claims := &domain.JWTClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(signingKey)
}

func ParseToken(tokenString string, secret string) (*domain.JWTClaims, error) {
	claims := &domain.JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}
