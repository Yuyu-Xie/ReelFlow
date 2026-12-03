package auth

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
)

var cachedSecret []byte

// 密钥管理
// 从环境变量读取签名密钥,并缓存在cachedSecret中避免重复读取
// 如果没配置,就随机生成一个32子节点密钥并WARNING日志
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
