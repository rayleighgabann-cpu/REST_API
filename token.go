package main

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "mysecretkey"

type Claim struct {
	Id   int    `json:"id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func generateToken(id int, role string) (string, error) {
	claims := Claim{Id: id, Role: role, RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 15))}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)
	return token.SignedString([]byte(secret))
}
func parseToken(tokenstr string) (*Claim, error) {
	token, err := jwt.ParseWithClaims(tokenstr, &Claim{}, func(t *jwt.Token) (any, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{jwt.SigningMethodHS384.Alg()}))
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claim)
	if !ok || !token.Valid {
		return nil, errors.New("token invaklid")
	}
	return claims, nil
}
