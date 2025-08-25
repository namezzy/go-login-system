package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// HTTP API 版本的登录系统
// 运行: go run . server

// APIResponse 通用API响应结构
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// LoginRequest 登录请求结构
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// RegisterRequest 注册请求结构
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

// LoginResponse 登录响应结构
type LoginResponse struct {
	SessionID string `json:"session_id"`
	Username  string `json:"username"`
	ExpiresAt string `json:"expires_at"`
}

// HTTPServer HTTP服务器
type HTTPServer struct {
	authService *AuthService
}

// NewHTTPServer 创建新的HTTP服务器
func NewHTTPServer(authService *AuthService) *HTTPServer {
	return &HTTPServer{authService: authService}
}

// writeJSON 写JSON响应
func (s *HTTPServer) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// registerHandler 注册处理器
func (s *HTTPServer) registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "只支持POST方法",
		})
		return
	}
	
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "请求格式错误",
		})
		return
	}
	
	err := s.authService.Register(req.Username, req.Password, req.Email)
	if err != nil {
		s.writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}
	
	s.writeJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "注册成功",
	})
}

// loginHandler 登录处理器
func (s *HTTPServer) loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "只支持POST方法",
		})
		return
	}
	
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "请求格式错误",
		})
		return
	}
	
	session, err := s.authService.Login(req.Username, req.Password)
	if err != nil {
		s.writeJSON(w, http.StatusUnauthorized, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}
	
	s.writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "登录成功",
		Data: LoginResponse{
			SessionID: session.ID,
			Username:  session.Username,
			ExpiresAt: session.Expires.Format("2006-01-02 15:04:05"),
		},
	})
}

// profileHandler 获取用户资料处理器
func (s *HTTPServer) profileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "只支持GET方法",
		})
		return
	}
	
	sessionID := r.Header.Get("Authorization")
	if sessionID == "" {
		s.writeJSON(w, http.StatusUnauthorized, APIResponse{
			Success: false,
			Message: "缺少Authorization头",
		})
		return
	}
	
	user, err := s.authService.GetUserProfile(sessionID)
	if err != nil {
		s.writeJSON(w, http.StatusUnauthorized, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}
	
	s.writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "获取资料成功",
		Data:    user,
	})
}

// logoutHandler 登出处理器
func (s *HTTPServer) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "只支持POST方法",
		})
		return
	}
	
	sessionID := r.Header.Get("Authorization")
	if sessionID == "" {
		s.writeJSON(w, http.StatusUnauthorized, APIResponse{
			Success: false,
			Message: "缺少Authorization头",
		})
		return
	}
	
	err := s.authService.Logout(sessionID)
	if err != nil {
		s.writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}
	
	s.writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "登出成功",
	})
}

// usersHandler 获取用户列表处理器
func (s *HTTPServer) usersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "只支持GET方法",
		})
		return
	}
	
	users := s.authService.db.ListUsers()
	s.writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "获取用户列表成功",
		Data:    users,
	})
}

// indexHandler 首页处理器
func (s *HTTPServer) indexHandler(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go 登录系统 API</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .endpoint { margin: 20px 0; padding: 15px; border: 1px solid #ddd; border-radius: 5px; }
        .method { font-weight: bold; color: #007acc; }
        .url { font-family: monospace; background: #f5f5f5; padding: 2px 5px; }
        pre { background: #f5f5f5; padding: 10px; border-radius: 3px; overflow-x: auto; }
    </style>
</head>
<body>
    <h1>Go 登录系统 HTTP API</h1>
    <p>这是一个基于HTTP API的登录系统，支持用户注册、登录、会话管理等功能。</p>
    
    <h2>API 端点</h2>
    
    <div class="endpoint">
        <h3><span class="method">POST</span> <span class="url">/api/register</span></h3>
        <p>用户注册</p>
        <pre>{
  "username": "testuser",
  "password": "password123",
  "email": "test@example.com"
}</pre>
    </div>
    
    <div class="endpoint">
        <h3><span class="method">POST</span> <span class="url">/api/login</span></h3>
        <p>用户登录</p>
        <pre>{
  "username": "testuser",
  "password": "password123"
}</pre>
    </div>
    
    <div class="endpoint">
        <h3><span class="method">GET</span> <span class="url">/api/profile</span></h3>
        <p>获取用户资料（需要在Authorization头中提供会话ID）</p>
    </div>
    
    <div class="endpoint">
        <h3><span class="method">POST</span> <span class="url">/api/logout</span></h3>
        <p>用户登出（需要在Authorization头中提供会话ID）</p>
    </div>
    
    <div class="endpoint">
        <h3><span class="method">GET</span> <span class="url">/api/users</span></h3>
        <p>获取所有用户列表</p>
    </div>
    
    <h2>使用示例</h2>
    <p>使用curl测试API：</p>
    <pre>
# 注册用户
curl -X POST http://localhost:8080/api/register -H "Content-Type: application/json" -d '{"username":"testuser","password":"password123","email":"test@example.com"}'

# 登录
curl -X POST http://localhost:8080/api/login -H "Content-Type: application/json" -d '{"username":"testuser","password":"password123"}'

# 获取资料（使用登录返回的session_id）
curl -X GET http://localhost:8080/api/profile -H "Authorization: YOUR_SESSION_ID"

# 登出
curl -X POST http://localhost:8080/api/logout -H "Authorization: YOUR_SESSION_ID"

# 获取用户列表
curl -X GET http://localhost:8080/api/users
    </pre>
    
    <h2>默认测试账户</h2>
    <ul>
        <li>用户名: admin, 密码: admin123</li>
        <li>用户名: test, 密码: test123</li>
    </ul>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// startHTTPServer 启动HTTP服务器
func startHTTPServer() {
	// 创建数据库和认证服务
	db := NewDatabase()
	authService := NewAuthService(db)
	
	// 创建默认用户
	authService.Register("admin", "admin123", "admin@example.com")
	authService.Register("test", "test123", "test@example.com")
	
	// 创建HTTP服务器
	server := NewHTTPServer(authService)
	
	// 设置路由
	http.HandleFunc("/", server.indexHandler)
	http.HandleFunc("/api/register", server.registerHandler)
	http.HandleFunc("/api/login", server.loginHandler)
	http.HandleFunc("/api/profile", server.profileHandler)
	http.HandleFunc("/api/logout", server.logoutHandler)
	http.HandleFunc("/api/users", server.usersHandler)
	
	fmt.Println("=== Go 登录系统 HTTP API 服务器 ===")
	fmt.Println("服务器启动在: http://localhost:8081")
	fmt.Println("API文档: http://localhost:8081")
	fmt.Println("按 Ctrl+C 停止服务器")
	fmt.Println()
	
	log.Fatal(http.ListenAndServe(":8081", nil))
}
