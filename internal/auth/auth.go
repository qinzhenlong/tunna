package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret []byte

// init 初始化 JWT 密钥
// 优先级：环境变量 JWT_SECRET > 自动生成（仅开发环境）
func init() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// 开发环境：自动生成随机密钥（每次启动都会变化，不适合生产环境）
		// 生产环境必须设置 JWT_SECRET 环境变量
		bytes := make([]byte, 32)
		if _, err := rand.Read(bytes); err != nil {
			panic(fmt.Sprintf("Failed to generate JWT secret: %v", err))
		}
		secret = hex.EncodeToString(bytes)
		fmt.Fprintf(os.Stderr, "WARNING: JWT_SECRET not set, using auto-generated secret (not suitable for production)\n")
	}
	jwtSecret = []byte(secret)
}

// Claims 表示 JWT 声明
type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// HashPassword 使用 bcrypt 对密码进行哈希
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash 比较密码和哈希值
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateToken 为用户生成 JWT 令牌
func GenerateToken(username string) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour) // 令牌在 24 小时后过期
	claims := &Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// ValidateToken 验证 JWT 令牌并返回用户名
func ValidateToken(tokenString string) (string, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil {
		return "", err
	}

	if !token.Valid {
		return "", errors.New("invalid token")
	}

	return claims.Username, nil
}

