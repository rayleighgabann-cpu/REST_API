package main

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

//	type Tikeninterface interface {
//		generateToken(id int, role string) (string, error)
//		parseToken(tokenstr string) (*Claim, error)
//	}
type Claim struct {
	Id   int    `json:"id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}
type Tokenization struct {
	secret []byte
}

func NewTokenization(secret []byte) *Tokenization {
	return &Tokenization{secret: secret}
}
func (t *Tokenization) generateToken(id int, role string) (string, error) {
	claims := Claim{Id: id, Role: role, RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 15))}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)
	return token.SignedString(t.secret)
}
func (t *Tokenization) parseToken(tokenstr string) (*Claim, error) {
	token, err := jwt.ParseWithClaims(tokenstr, &Claim{}, func(to *jwt.Token) (any, error) { return t.secret, nil }, jwt.WithValidMethods([]string{jwt.SigningMethodHS384.Alg()}))
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claim)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}
