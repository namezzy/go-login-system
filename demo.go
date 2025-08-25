package main

import (
	"fmt"
	"time"
)

// 这个文件演示了登录系统的各种功能
func demonstrateLoginSystem() {
	fmt.Println("=== Go 登录系统功能演示 ===\n")
	
	// 1. 创建数据库和认证服务
	db := NewDatabase()
	authService := NewAuthService(db)
	
	// 2. 注册用户
	fmt.Println("1. 用户注册演示:")
	users := []struct {
		username, password, email string
	}{
		{"alice", "alice123", "alice@example.com"},
		{"bob", "bob123", "bob@example.com"},
		{"charlie", "charlie123", "charlie@example.com"},
	}
	
	for _, u := range users {
		err := authService.Register(u.username, u.password, u.email)
		if err != nil {
			fmt.Printf("❌ 注册失败 %s: %v\n", u.username, err)
		} else {
			fmt.Printf("✅ 成功注册用户: %s\n", u.username)
		}
	}
	
	// 测试重复注册
	err := authService.Register("alice", "newpassword", "alice2@example.com")
	fmt.Printf("❌ 重复注册测试: %v\n", err)
	
	fmt.Println()
	
	// 3. 登录测试
	fmt.Println("2. 用户登录演示:")
	
	// 正确登录
	session1, err := authService.Login("alice", "alice123")
	if err != nil {
		fmt.Printf("❌ 登录失败: %v\n", err)
	} else {
		fmt.Printf("✅ Alice 登录成功，会话ID: %s\n", session1.ID)
	}
	
	// 错误密码
	_, err = authService.Login("alice", "wrongpassword")
	fmt.Printf("❌ 错误密码测试: %v\n", err)
	
	// 不存在的用户
	_, err = authService.Login("nonexistent", "password")
	fmt.Printf("❌ 不存在用户测试: %v\n", err)
	
	fmt.Println()
	
	// 4. 会话验证
	fmt.Println("3. 会话验证演示:")
	
	if session1 != nil {
		user, err := authService.ValidateSession(session1.ID)
		if err != nil {
			fmt.Printf("❌ 会话验证失败: %v\n", err)
		} else {
			fmt.Printf("✅ 会话有效，用户: %s\n", user.Username)
		}
		
		// 获取用户资料
		profile, err := authService.GetUserProfile(session1.ID)
		if err != nil {
			fmt.Printf("❌ 获取资料失败: %v\n", err)
		} else {
			fmt.Printf("✅ 用户资料: %s\n", profile.String())
		}
	}
	
	// 无效会话测试
	_, err = authService.ValidateSession("invalid_session_id")
	fmt.Printf("❌ 无效会话测试: %v\n", err)
	
	fmt.Println()
	
	// 5. 多用户登录
	fmt.Println("4. 多用户登录演示:")
	
	session2, _ := authService.Login("bob", "bob123")
	session3, _ := authService.Login("charlie", "charlie123")
	
	fmt.Printf("✅ Bob 会话: %s\n", session2.ID)
	fmt.Printf("✅ Charlie 会话: %s\n", session3.ID)
	
	fmt.Println()
	
	// 6. 登出功能
	fmt.Println("5. 用户登出演示:")
	
	if session1 != nil {
		err = authService.Logout(session1.ID)
		if err != nil {
			fmt.Printf("❌ 登出失败: %v\n", err)
		} else {
			fmt.Printf("✅ Alice 登出成功\n")
		}
		
		// 验证登出后会话无效
		_, err = authService.ValidateSession(session1.ID)
		fmt.Printf("❌ 登出后会话验证: %v\n", err)
	}
	
	fmt.Println()
	
	// 7. 列出所有用户
	fmt.Println("6. 系统用户列表:")
	userList := db.ListUsers()
	for i, user := range userList {
		fmt.Printf("%d. %s\n", i+1, user.String())
	}
	
	fmt.Println()
	
	// 8. 会话过期测试（模拟）
	fmt.Println("7. 会话过期演示:")
	
	// 创建一个短期会话来模拟过期
	if session2 != nil {
		// 手动设置会话过期时间为过去时间
		db.mu.Lock()
		if sess, exists := db.sessions[session2.ID]; exists {
			sess.Expires = time.Now().Add(-1 * time.Hour) // 设置为1小时前过期
		}
		db.mu.Unlock()
		
		_, err = authService.ValidateSession(session2.ID)
		fmt.Printf("❌ 过期会话验证: %v\n", err)
	}
	
	// 9. 清理过期会话
	fmt.Println("\n8. 清理过期会话:")
	cleaned := authService.CleanExpiredSessions()
	fmt.Printf("✅ 清理了 %d 个过期会话\n", cleaned)
	
	// 10. 输入验证测试
	fmt.Println("\n9. 输入验证演示:")
	
	// 用户名太短
	err = authService.Register("ab", "password123", "ab@example.com")
	fmt.Printf("❌ 用户名太短: %v\n", err)
	
	// 密码太短
	err = authService.Register("validuser", "123", "valid@example.com")
	fmt.Printf("❌ 密码太短: %v\n", err)
	
	// 邮箱为空
	err = authService.Register("validuser", "password123", "")
	fmt.Printf("❌ 邮箱为空: %v\n", err)
	
	fmt.Println("\n=== 演示完成 ===")
}
