package auth

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const tokenTTL = 30 * 24 * time.Hour

var jwtSecret []byte

// MustInitJWT lê JWT_SECRET do ambiente e encerra o processo se faltar,
// igual ao InitDatabase falhando rápido quando DATABASE_DSN está errado.
// minSecretLen força um segredo com entropia mínima razoável (256 bits em
// ASCII) — um segredo curto permite forjar tokens por força bruta offline.
const minSecretLen = 32

func MustInitJWT() {
	s := os.Getenv("JWT_SECRET")
	if len(s) < minSecretLen {
		log.Fatalf("JWT_SECRET precisa ter ao menos %d caracteres (ex: openssl rand -hex 32)", minSecretLen)
	}
	jwtSecret = []byte(s)
}

type Claims struct {
	HouseholdID string `json:"household_id"`
	Role        string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken emite um token para userID. householdID/role ficam vazios
// até o usuário criar ou entrar em uma tulha.
func GenerateToken(userID, householdID, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		HouseholdID: householdID,
		Role:        role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de assinatura inesperado")
		}
		return jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("token inválido ou expirado")
	}
	return claims, nil
}
