package main

import (
	"crypto/sha256"
	"fmt"
	"time"
)

// User 用户结构体
type User struct {
	ID       int       `json:"id"`
	Username string    `json:"username"`
	Password string    `json:"password"` // 存储hash后的密码
	Email    string    `json:"email"`
	Created  time.Time `json:"created"`
}

// NewUser 创建新用户
func NewUser(username, password, email string) *User {
	return &User{
		Username: username,
		Password: hashPassword(password),
		Email:    email,
		Created:  time.Now(),
	}
}

// hashPassword 对密码进行哈希加密
func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", hash)
}

// CheckPassword 验证密码是否正确
func (u *User) CheckPassword(password string) bool {
	return u.Password == hashPassword(password)
}

// String 用户信息的字符串表示
func (u *User) String() string {
	return fmt.Sprintf("User{ID: %d, Username: %s, Email: %s, Created: %s}",
		u.ID, u.Username, u.Email, u.Created.Format("2006-01-02 15:04:05"))
}
