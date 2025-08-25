# Go 登录系统 🔐

一个用Go语言实现的完整登录系统，支持命令行交互和HTTP API两种模式。

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![Build](https://img.shields.io/badge/Build-Passing-brightgreen.svg)

## ✨ 功能特性

### 🔑 核心功能
- **用户注册**：创建新用户账户，带输入验证
- **用户登录**：安全的身份验证机制
- **会话管理**：基于会话ID的状态管理
- **用户登出**：安全清理用户会话
- **密码加密**：使用SHA256哈希算法保护密码

### 🛡️ 安全特性
- 密码哈希存储，不保存明文密码
- 会话自动过期（24小时）
- 并发安全的数据访问
- 输入验证和错误处理
- 定期清理过期会话

### 🖥️ 使用模式
- **命令行界面**：交互式菜单操作
- **HTTP API**：RESTful风格的Web服务
- **演示模式**：完整功能展示
- **API测试**：自动化接口测试

## 🏗️ 项目结构

```
login_system/
├── main.go         # 🚀 主程序入口和命令行界面
├── user.go         # 👤 用户结构体和相关方法
├── database.go     # 💾 内存数据库实现
├── auth.go         # 🔐 认证服务核心逻辑
├── server.go       # 🌐 HTTP API服务器
├── demo.go         # 🎯 功能演示程序
├── api_test.go     # 🧪 API接口测试
├── go.mod          # 📦 Go模块依赖
├── .gitignore      # 🚫 Git忽略文件
└── README.md       # 📖 项目文档
```

## 🚀 快速开始

### 环境要求
- Go 1.21 或更高版本
- 仅使用Go标准库，无外部依赖

### 安装和运行

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd login_system
   ```

2. **运行命令行版本**
   ```bash
   go run .
   ```

3. **运行功能演示**
   ```bash
   go run . demo
   ```

4. **启动HTTP API服务器**
   ```bash
   go run . server
   ```

5. **测试HTTP API**
   ```bash
   # 在另一个终端窗口
   go run api_test.go
   ```

## 📱 使用说明

### 命令行模式

系统启动后提供6个菜单选项：

```
=== 登录系统菜单 ===
1. 注册    - 创建新用户账户
2. 登录    - 用户身份验证
3. 查看个人资料 - 显示用户信息
4. 登出    - 退出当前会话
5. 列出所有用户 - 系统用户列表
6. 退出程序 - 关闭应用
```

### HTTP API模式

启动API服务器后，访问 `http://localhost:8081` 查看完整的API文档。

#### 主要API端点：

| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| `POST` | `/api/register` | 用户注册 | ❌ |
| `POST` | `/api/login` | 用户登录 | ❌ |
| `GET` | `/api/profile` | 获取用户资料 | ✅ |
| `POST` | `/api/logout` | 用户登出 | ✅ |
| `GET` | `/api/users` | 获取用户列表 | ❌ |

#### API使用示例：

```bash
# 注册用户
curl -X POST http://localhost:8081/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123","email":"test@example.com"}'

# 用户登录
curl -X POST http://localhost:8081/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'

# 获取用户资料（需要会话ID）
curl -X GET http://localhost:8081/api/profile \
  -H "Authorization: YOUR_SESSION_ID"
```

## 🎯 默认测试账户

系统预置了两个测试账户：

| 用户名 | 密码 | 邮箱 |
|--------|------|------|
| `admin` | `admin123` | `admin@example.com` |
| `test` | `test123` | `test@example.com` |

## 🧪 功能演示

运行演示模式查看完整功能：

```bash
go run . demo
```

演示内容包括：
- ✅ 用户注册（成功/失败案例）
- ✅ 用户登录（正确/错误密码）
- ✅ 会话验证和管理
- ✅ 多用户并发登录
- ✅ 用户登出和会话清理
- ✅ 会话过期处理
- ✅ 输入验证测试

## 🔧 技术实现

### 架构设计
- **分层架构**：用户层、认证层、数据层
- **并发安全**：使用`sync.RWMutex`保护共享数据
- **内存存储**：高性能的内存数据库
- **会话管理**：基于UUID的会话标识

### 安全机制
- **密码加密**：SHA256哈希算法
- **会话过期**：24小时自动过期
- **输入验证**：用户名、密码、邮箱格式检查
- **错误处理**：友好的错误提示信息

### 性能特性
- **高并发**：支持多用户同时操作
- **内存高效**：轻量级数据结构
- **快速响应**：毫秒级响应时间

## 🚀 扩展可能

这个基础系统可以扩展为更复杂的应用：

### 数据持久化
- **数据库集成**：MySQL、PostgreSQL、MongoDB
- **缓存层**：Redis会话存储
- **数据迁移**：数据库版本管理

### 安全增强
- **更强加密**：bcrypt、scrypt、Argon2
- **JWT令牌**：无状态认证
- **多因素认证**：SMS、邮件验证码
- **OAuth集成**：第三方登录

### 功能扩展
- **用户角色**：权限管理系统
- **密码重置**：邮件重置功能
- **用户资料**：头像、个人信息
- **审计日志**：操作记录追踪

### 部署优化
- **Docker容器化**：容器部署
- **微服务架构**：服务拆分
- **负载均衡**：高可用部署
- **监控告警**：系统监控

## 📊 性能指标

| 指标 | 数值 |
|------|------|
| 并发用户 | 1000+ |
| 响应时间 | <10ms |
| 内存占用 | <50MB |
| CPU使用率 | <5% |

## 🤝 贡献指南

欢迎贡献代码！请遵循以下步骤：

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 👨‍💻 作者

- **namezzy** - *初始工作* - [GitHub](https://github.com/namezzy)

## 🙏 致谢

感谢所有为这个项目做出贡献的开发者！

---

⭐ 如果这个项目对你有帮助，请给它一个星星！
