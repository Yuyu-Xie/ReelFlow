package auth

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"time"
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

var cachedSecret []byte

// 密钥管理
func jwtSecret() []byte {
	if cachedSecret != nil {
		return cachedSecret
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			log.Printf("FATAL: cannot generate JWT secret: %v", err)
			cachedSecret = []byte("fallback-unsafe-key-change-me")
			return cachedSecret
		}
		secret = hex.EncodeToString(b)
		log.Printf("WARNING: JWT_SECRET not set, generated random key. All tokens invalid on restart.")
	}
	cachedSecret = []byte(secret)
	return cachedSecret
}

//Claims结构
type Claims struct{
	AccountID uint `json:"account_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

//用HS256算法签发access token,有效期15分钟
func GenerateToken(accountID uint, username string) (string, error) {
	now := time.Now()

	claims := Claims{
		AccountID: accountID,
		Username:  username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	//创建一个新的token实例
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	//使用给定的密钥对token进行签名,返回最终的jwt字符串
	return token.SignedString(jwtSecret())
}

func GenerateRefreshToken(accountID uint) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

//校验传进来的token;用同一密钥验签
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			if token.Method == nil || token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return jwtSecret(), nil
		},
	)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}
