package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	// 检查命令行参数
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "demo":
			demonstrateLoginSystem()
			return
		case "server":
			startHTTPServer()
			return
		}
	}
	
	// 创建数据库和认证服务
	db := NewDatabase()
	authService := NewAuthService(db)
	
	// 预先创建一些测试用户
	fmt.Println("=== 初始化系统 ===")
	authService.Register("admin", "admin123", "admin@example.com")
	authService.Register("test", "test123", "test@example.com")
	fmt.Println("已创建测试用户: admin (密码: admin123), test (密码: test123)")
	fmt.Println("提示:")
	fmt.Println("  运行 'go run . demo' 可查看功能演示")
	fmt.Println("  运行 'go run . server' 可启动HTTP API服务器")
	fmt.Println("  运行 'go run api_test.go' 可测试HTTP API (需先启动服务器)")
	fmt.Println()
	
	// 启动定期清理过期会话的协程
	go func() {
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				authService.CleanExpiredSessions()
			}
		}
	}()
	
	// 当前登录的用户会话
	var currentSession *Session
	
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		fmt.Println("\n=== 登录系统菜单 ===")
		fmt.Println("1. 注册")
		fmt.Println("2. 登录")
		fmt.Println("3. 查看个人资料")
		fmt.Println("4. 登出")
		fmt.Println("5. 列出所有用户")
		fmt.Println("6. 退出程序")
		fmt.Print("请选择操作 (1-6): ")
		
		if !scanner.Scan() {
			break
		}
		
		choice := strings.TrimSpace(scanner.Text())
		
		switch choice {
		case "1":
			handleRegister(scanner, authService)
		case "2":
			currentSession = handleLogin(scanner, authService)
		case "3":
			handleProfile(currentSession, authService)
		case "4":
			currentSession = handleLogout(currentSession, authService)
		case "5":
			handleListUsers(db)
		case "6":
			fmt.Println("感谢使用！再见！")
			return
		default:
			fmt.Println("无效的选择，请重新输入")
		}
	}
}

// handleRegister 处理用户注册
func handleRegister(scanner *bufio.Scanner, authService *AuthService) {
	fmt.Println("\n=== 用户注册 ===")
	
	fmt.Print("请输入用户名: ")
	if !scanner.Scan() {
		return
	}
	username := strings.TrimSpace(scanner.Text())
	
	fmt.Print("请输入密码: ")
	if !scanner.Scan() {
		return
	}
	password := strings.TrimSpace(scanner.Text())
	
	fmt.Print("请输入邮箱: ")
	if !scanner.Scan() {
		return
	}
	email := strings.TrimSpace(scanner.Text())
	
	err := authService.Register(username, password, email)
	if err != nil {
		fmt.Printf("注册失败: %v\n", err)
		return
	}
	
	fmt.Printf("用户 %s 注册成功！\n", username)
}

// handleLogin 处理用户登录
func handleLogin(scanner *bufio.Scanner, authService *AuthService) *Session {
	fmt.Println("\n=== 用户登录 ===")
	
	fmt.Print("请输入用户名: ")
	if !scanner.Scan() {
		return nil
	}
	username := strings.TrimSpace(scanner.Text())
	
	fmt.Print("请输入密码: ")
	if !scanner.Scan() {
		return nil
	}
	password := strings.TrimSpace(scanner.Text())
	
	session, err := authService.Login(username, password)
	if err != nil {
		fmt.Printf("登录失败: %v\n", err)
		return nil
	}
	
	fmt.Printf("登录成功！欢迎 %s\n", username)
	fmt.Printf("会话将在 %s 过期\n", session.Expires.Format("2006-01-02 15:04:05"))
	return session
}

// handleProfile 处理查看个人资料
func handleProfile(session *Session, authService *AuthService) {
	if session == nil {
		fmt.Println("请先登录")
		return
	}
	
	fmt.Println("\n=== 个人资料 ===")
	
	user, err := authService.GetUserProfile(session.ID)
	if err != nil {
		fmt.Printf("获取用户资料失败: %v\n", err)
		return
	}
	
	fmt.Printf("用户ID: %d\n", user.ID)
	fmt.Printf("用户名: %s\n", user.Username)
	fmt.Printf("邮箱: %s\n", user.Email)
	fmt.Printf("注册时间: %s\n", user.Created.Format("2006-01-02 15:04:05"))
	
	sessionInfo, _ := authService.GetSessionInfo(session.ID)
	if sessionInfo != nil {
		fmt.Printf("当前会话ID: %s\n", sessionInfo.ID)
		fmt.Printf("会话创建时间: %s\n", sessionInfo.Created.Format("2006-01-02 15:04:05"))
		fmt.Printf("会话过期时间: %s\n", sessionInfo.Expires.Format("2006-01-02 15:04:05"))
	}
}

// handleLogout 处理用户登出
func handleLogout(session *Session, authService *AuthService) *Session {
	if session == nil {
		fmt.Println("您还没有登录")
		return nil
	}
	
	fmt.Println("\n=== 用户登出 ===")
	
	err := authService.Logout(session.ID)
	if err != nil {
		fmt.Printf("登出失败: %v\n", err)
		return session
	}
	
	fmt.Println("登出成功！")
	return nil
}

// handleListUsers 处理列出所有用户
func handleListUsers(db *Database) {
	fmt.Println("\n=== 所有用户列表 ===")
	
	users := db.ListUsers()
	if len(users) == 0 {
		fmt.Println("暂无用户")
		return
	}
	
	for i, user := range users {
		fmt.Printf("%d. %s\n", i+1, user.String())
	}
}
