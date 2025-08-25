package main

import (
	"fmt"
	"time"
)

// AuthService 认证服务
type AuthService struct {
	db *Database
}

// NewAuthService 创建新的认证服务
func NewAuthService(db *Database) *AuthService {
	return &AuthService{db: db}
}

// Register 注册新用户
func (as *AuthService) Register(username, password, email string) error {
	// 基本验证
	if len(username) < 3 {
		return fmt.Errorf("用户名长度至少需要3个字符")
	}
	if len(password) < 6 {
		return fmt.Errorf("密码长度至少需要6个字符")
	}
	if email == "" {
		return fmt.Errorf("邮箱不能为空")
	}
	
	return as.db.RegisterUser(username, password, email)
}

// Login 用户登录
func (as *AuthService) Login(username, password string) (*Session, error) {
	// 验证用户凭据
	user, err := as.db.AuthenticateUser(username, password)
	if err != nil {
		return nil, err
	}
	
	// 创建会话
	session := as.db.CreateSession(user.Username)
	
	fmt.Printf("用户 %s 登录成功，会话ID: %s\n", user.Username, session.ID)
	return session, nil
}

// Logout 用户登出
func (as *AuthService) Logout(sessionID string) error {
	// 验证会话是否存在
	session, err := as.db.ValidateSession(sessionID)
	if err != nil {
		return err
	}
	
	// 删除会话
	err = as.db.DeleteSession(sessionID)
	if err != nil {
		return err
	}
	
	fmt.Printf("用户 %s 已登出\n", session.Username)
	return nil
}

// ValidateSession 验证会话
func (as *AuthService) ValidateSession(sessionID string) (*User, error) {
	// 验证会话
	session, err := as.db.ValidateSession(sessionID)
	if err != nil {
		return nil, err
	}
	
	// 获取用户信息
	user, err := as.db.GetUser(session.Username)
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

// GetUserProfile 获取用户资料
func (as *AuthService) GetUserProfile(sessionID string) (*User, error) {
	return as.ValidateSession(sessionID)
}

// IsSessionValid 检查会话是否有效
func (as *AuthService) IsSessionValid(sessionID string) bool {
	_, err := as.db.ValidateSession(sessionID)
	return err == nil
}

// GetSessionInfo 获取会话信息
func (as *AuthService) GetSessionInfo(sessionID string) (*Session, error) {
	return as.db.ValidateSession(sessionID)
}

// CleanExpiredSessions 清理过期会话（可以定期调用）
func (as *AuthService) CleanExpiredSessions() int {
	as.db.mu.Lock()
	defer as.db.mu.Unlock()
	
	count := 0
	now := time.Now()
	
	for sessionID, session := range as.db.sessions {
		if now.After(session.Expires) {
			delete(as.db.sessions, sessionID)
			count++
		}
	}
	
	if count > 0 {
		fmt.Printf("清理了 %d 个过期会话\n", count)
	}
	
	return count
}
