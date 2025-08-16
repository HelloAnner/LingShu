# 全自动化 AI 内容生成与发布平台

## 项目概述

这是一个多租户、基于 Web 的自动化内容处理平台。用户可以通过图形化界面，以分步向导的形式创建和管理内容处理任务。每个任务都将按照用户配置的周期，自动执行"信息获取、筛选、处理、生成、发布"的完整流水线。

## 技术栈

### 后端
- **语言**: Go 1.21+
- **Web框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL 8.0+
- **任务调度**: gocron
- **认证**: JWT

### 前端
- **框架**: Vue 3 (Composition API)
- **构建工具**: Vite
- **UI库**: Element Plus
- **状态管理**: Pinia

### 部署
- **容器化**: Docker & Docker Compose

## 项目结构

```
LingShu/
├── backend/                 # Go后端服务
│   ├── cmd/                # 应用入口
│   ├── internal/           # 内部包
│   │   ├── api/           # API路由和处理器
│   │   ├── auth/          # 认证模块
│   │   ├── config/        # 配置管理
│   │   ├── database/      # 数据库连接和迁移
│   │   ├── models/        # 数据模型
│   │   ├── scheduler/     # 任务调度器
│   │   ├── services/      # 业务逻辑服务
│   │   └── utils/         # 工具函数
│   ├── go.mod
│   └── go.sum
├── frontend/               # Vue前端应用
│   ├── src/
│   │   ├── components/    # 可复用组件
│   │   ├── views/         # 页面组件
│   │   ├── stores/        # Pinia状态管理
│   │   ├── router/        # 路由配置
│   │   ├── api/           # API调用
│   │   └── utils/         # 工具函数
│   ├── package.json
│   └── vite.config.js
├── docker-compose.yml      # Docker编排文件
├── .env.example           # 环境变量示例
└── README.md              # 项目说明
```

## 快速开始

### 使用 Docker Compose（推荐）

1. 克隆项目并进入目录
2. 复制环境变量文件：`cp .env.example .env`
3. 启动服务：`docker-compose up -d`
4. 访问前端：http://localhost:3000
5. 后端API：http://localhost:8080

### 本地开发

#### 后端开发
```bash
cd backend
go mod tidy
go run cmd/main.go
```

#### 前端开发
```bash
cd frontend
npm install
npm run dev
```

## 功能特性

### 核心功能
- 🔐 用户认证与授权
- 📋 任务管理（创建、编辑、删除）
- ⏰ 灵活的任务调度（简单周期 + Cron表达式）
- 🔄 五步自动化流水线：
  1. **信息获取**: RSS源数据抓取
  2. **内容筛选**: 基于LLM和关键词的智能过滤
  3. **内容处理**: LLM驱动的内容生成和转换
  4. **格式输出**: Markdown文件夹或PDF生成
  5. **内容发布**: 邮件发送、Webhook通知

### 用户界面
- 📊 直观的任务管理控制台
- 🧙‍♂️ 分步式任务创建向导
- 📈 任务执行历史和日志查看
- 🎨 现代化商务风格界面

## 开发路线图

- [x] 项目架构设计
- [ ] 后端核心服务开发
- [ ] 前端界面开发
- [ ] 任务调度器集成
- [ ] Docker部署配置
- [ ] 系统测试与优化

## 贡献指南

欢迎提交 Issue 和 Pull Request 来帮助改进项目。

## 许可证

MIT License