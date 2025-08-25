package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Database 简单的内存数据库
type Database struct {
	users    map[string]*User // username -> User
	sessions map[string]*Session // sessionID -> Session
	userID   int
	mu       sync.RWMutex
}

// Session 会话结构体
type Session struct {
	ID       string    `json:"id"`
	Username string    `json:"username"`
	Created  time.Time `json:"created"`
	Expires  time.Time `json:"expires"`
}

// NewDatabase 创建新的数据库实例
func NewDatabase() *Database {
	return &Database{
		users:    make(map[string]*User),
		sessions: make(map[string]*Session),
		userID:   1,
	}
}

// RegisterUser 注册新用户
func (db *Database) RegisterUser(username, password, email string) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	// 检查用户名是否已存在
	if _, exists := db.users[username]; exists {
		return errors.New("用户名已存在")
	}
	
	// 创建新用户
	user := NewUser(username, password, email)
	user.ID = db.userID
	db.userID++
	
	db.users[username] = user
	return nil
}

// AuthenticateUser 验证用户登录
func (db *Database) AuthenticateUser(username, password string) (*User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	user, exists := db.users[username]
	if !exists {
		return nil, errors.New("用户不存在")
	}
	
	if !user.CheckPassword(password) {
		return nil, errors.New("密码错误")
	}
	
	return user, nil
}

// CreateSession 创建用户会话
func (db *Database) CreateSession(username string) *Session {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	sessionID := fmt.Sprintf("sess_%d_%d", time.Now().Unix(), len(db.sessions))
	session := &Session{
		ID:       sessionID,
		Username: username,
		Created:  time.Now(),
		Expires:  time.Now().Add(24 * time.Hour), // 24小时后过期
	}
	
	db.sessions[sessionID] = session
	return session
}

// ValidateSession 验证会话是否有效
func (db *Database) ValidateSession(sessionID string) (*Session, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	session, exists := db.sessions[sessionID]
	if !exists {
		return nil, errors.New("会话不存在")
	}
	
	if time.Now().After(session.Expires) {
		return nil, errors.New("会话已过期")
	}
	
	return session, nil
}

// DeleteSession 删除会话（登出）
func (db *Database) DeleteSession(sessionID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	if _, exists := db.sessions[sessionID]; !exists {
		return errors.New("会话不存在")
	}
	
	delete(db.sessions, sessionID)
	return nil
}

// GetUser 根据用户名获取用户信息
func (db *Database) GetUser(username string) (*User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	user, exists := db.users[username]
	if !exists {
		return nil, errors.New("用户不存在")
	}
	
	return user, nil
}

// ListUsers 列出所有用户（用于调试）
func (db *Database) ListUsers() []*User {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	users := make([]*User, 0, len(db.users))
	for _, user := range db.users {
		users = append(users, user)
	}
	return users
}
