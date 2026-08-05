package jwtutils

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JwtHelper struct {
	publicKey  *rsa.PublicKey
	privateKey *rsa.PrivateKey
}

type TokenInfo struct {
	Jti    string
	Type   string
	UserId string
	Email  string
}

type TokenClaims struct {
	jwt.RegisteredClaims
	TokenInfo
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("invalid private key")
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	privateKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not rsa private key")
	}

	return privateKey, nil
}

func loadPublicKey(path string) (*rsa.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("invalid public key")
	}

	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	publicKey, ok := key.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not rsa public key")
	}

	return publicKey, nil
}

func New(publicKeyPath, privateKeyPath string) (*JwtHelper, error) {
	publicKey, err := loadPublicKey(publicKeyPath)
	if err != nil {
		return nil, err
	}

	privateKey, err := loadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, err
	}

	return &JwtHelper{
		publicKey:  publicKey,
		privateKey: privateKey,
	}, nil
}

func (jwtHelper JwtHelper) CreateToken(jti string, typeToken string, userId string, email string, ttlSecond int) (string, error) {
	claims := &TokenClaims{
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Second * time.Duration(ttlSecond))),
		},
		TokenInfo{Jti: jti, UserId: userId, Email: email, Type: typeToken},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	return token.SignedString(jwtHelper.privateKey)
}

func (jwtHelper JwtHelper) ParseToken(jwtToken string) (TokenInfo, error) {
	token, err := jwt.ParseWithClaims(jwtToken, &TokenClaims{}, func(token *jwt.Token) (any, error) {
		return jwtHelper.publicKey, nil
	})

	var customerInfo TokenInfo
	if err != nil {
		return customerInfo, err
	}

	claims := token.Claims.(*TokenClaims)
	return claims.TokenInfo, nil
}
