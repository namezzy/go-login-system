package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// 这个文件包含HTTP API的测试函数
// 需要先启动服务器: go run . server
// 然后在另一个终端运行: go run api_test.go

const baseURL = "http://localhost:8081"

// testRegister 测试用户注册API
func testRegister() {
	fmt.Println("=== 测试用户注册 API ===")
	
	// 测试数据
	users := []RegisterRequest{
		{"alice_api", "alice123", "alice_api@example.com"},
		{"bob_api", "bob123", "bob_api@example.com"},
		{"alice_api", "different_password", "different@example.com"}, // 重复用户名
	}
	
	for i, user := range users {
		data, _ := json.Marshal(user)
		resp, err := http.Post(baseURL+"/api/register", "application/json", bytes.NewBuffer(data))
		
		if err != nil {
			fmt.Printf("请求失败: %v\n", err)
			continue
		}
		
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		
		var result APIResponse
		json.Unmarshal(body, &result)
		
		status := "✅"
		if !result.Success {
			status = "❌"
		}
		
		fmt.Printf("%s 用户 %d: %s (状态: %d)\n", status, i+1, result.Message, resp.StatusCode)
	}
	fmt.Println()
}

// testLogin 测试用户登录API
func testLogin() string {
	fmt.Println("=== 测试用户登录 API ===")
	
	// 正确登录
	loginData := LoginRequest{Username: "alice_api", Password: "alice123"}
	data, _ := json.Marshal(loginData)
	resp, err := http.Post(baseURL+"/api/login", "application/json", bytes.NewBuffer(data))
	
	if err != nil {
		fmt.Printf("❌ 登录请求失败: %v\n", err)
		return ""
	}
	
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	
	var result APIResponse
	json.Unmarshal(body, &result)
	
	if result.Success {
		loginResp := result.Data.(map[string]interface{})
		sessionID := loginResp["session_id"].(string)
		fmt.Printf("✅ 登录成功: %s\n", result.Message)
		fmt.Printf("   会话ID: %s\n", sessionID)
		fmt.Printf("   过期时间: %s\n", loginResp["expires_at"])
		
		// 测试错误密码
		wrongLogin := LoginRequest{Username: "alice_api", Password: "wrongpassword"}
		wrongData, _ := json.Marshal(wrongLogin)
		wrongResp, _ := http.Post(baseURL+"/api/login", "application/json", bytes.NewBuffer(wrongData))
		wrongBody, _ := io.ReadAll(wrongResp.Body)
		wrongResp.Body.Close()
		
		var wrongResult APIResponse
		json.Unmarshal(wrongBody, &wrongResult)
		fmt.Printf("❌ 错误密码测试: %s\n", wrongResult.Message)
		
		fmt.Println()
		return sessionID
	} else {
		fmt.Printf("❌ 登录失败: %s\n", result.Message)
		fmt.Println()
		return ""
	}
}

// testProfile 测试获取用户资料API
func testProfile(sessionID string) {
	fmt.Println("=== 测试获取用户资料 API ===")
	
	if sessionID == "" {
		fmt.Println("❌ 无有效会话ID")
		return
	}
	
	client := &http.Client{}
	req, _ := http.NewRequest("GET", baseURL+"/api/profile", nil)
	req.Header.Set("Authorization", sessionID)
	
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ 请求失败: %v\n", err)
		return
	}
	
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	
	var result APIResponse
	json.Unmarshal(body, &result)
	
	if result.Success {
		fmt.Printf("✅ 获取资料成功: %s\n", result.Message)
		userData, _ := json.MarshalIndent(result.Data, "   ", "  ")
		fmt.Printf("   用户数据: %s\n", string(userData))
	} else {
		fmt.Printf("❌ 获取资料失败: %s\n", result.Message)
	}
	
	// 测试无效会话
	req2, _ := http.NewRequest("GET", baseURL+"/api/profile", nil)
	req2.Header.Set("Authorization", "invalid_session")
	resp2, _ := client.Do(req2)
	body2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	
	var result2 APIResponse
	json.Unmarshal(body2, &result2)
	fmt.Printf("❌ 无效会话测试: %s\n", result2.Message)
	
	fmt.Println()
}

// testUsers 测试获取用户列表API
func testUsers() {
	fmt.Println("=== 测试获取用户列表 API ===")
	
	resp, err := http.Get(baseURL + "/api/users")
	if err != nil {
		fmt.Printf("❌ 请求失败: %v\n", err)
		return
	}
	
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	
	var result APIResponse
	json.Unmarshal(body, &result)
	
	if result.Success {
		fmt.Printf("✅ 获取用户列表成功: %s\n", result.Message)
		users := result.Data.([]interface{})
		fmt.Printf("   用户数量: %d\n", len(users))
		for i, user := range users {
			userData, _ := json.Marshal(user)
			var u User
			json.Unmarshal(userData, &u)
			fmt.Printf("   %d. %s <%s>\n", i+1, u.Username, u.Email)
		}
	} else {
		fmt.Printf("❌ 获取用户列表失败: %s\n", result.Message)
	}
	
	fmt.Println()
}

// testLogout 测试用户登出API
func testLogout(sessionID string) {
	fmt.Println("=== 测试用户登出 API ===")
	
	if sessionID == "" {
		fmt.Println("❌ 无有效会话ID")
		return
	}
	
	client := &http.Client{}
	req, _ := http.NewRequest("POST", baseURL+"/api/logout", nil)
	req.Header.Set("Authorization", sessionID)
	
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ 请求失败: %v\n", err)
		return
	}
	
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	
	var result APIResponse
	json.Unmarshal(body, &result)
	
	if result.Success {
		fmt.Printf("✅ 登出成功: %s\n", result.Message)
		
		// 验证登出后会话无效
		req2, _ := http.NewRequest("GET", baseURL+"/api/profile", nil)
		req2.Header.Set("Authorization", sessionID)
		resp2, _ := client.Do(req2)
		body2, _ := io.ReadAll(resp2.Body)
		resp2.Body.Close()
		
		var result2 APIResponse
		json.Unmarshal(body2, &result2)
		fmt.Printf("❌ 登出后访问验证: %s\n", result2.Message)
	} else {
		fmt.Printf("❌ 登出失败: %s\n", result.Message)
	}
	
	fmt.Println()
}

// checkServerRunning 检查服务器是否运行
func checkServerRunning() bool {
	client := &http.Client{Timeout: 2 * time.Second}
	_, err := client.Get(baseURL)
	return err == nil
}

func main() {
	fmt.Println("=== HTTP API 测试开始 ===")
	fmt.Printf("目标服务器: %s\n\n", baseURL)
	
	// 检查服务器是否运行
	if !checkServerRunning() {
		fmt.Println("❌ 服务器未运行!")
		fmt.Println("请先在另一个终端运行: go run . server")
		return
	}
	
	fmt.Println("✅ 服务器正在运行\n")
	
	// 执行测试
	testRegister()
	sessionID := testLogin()
	testProfile(sessionID)
	testUsers()
	testLogout(sessionID)
	
	fmt.Println("=== HTTP API 测试完成 ===")
}
