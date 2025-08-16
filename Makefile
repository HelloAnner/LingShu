# LingShu项目Makefile

.PHONY: help dev build clean docker-build docker-up docker-down docker-logs test lint format install-deps

# 默认目标
help:
	@echo "LingShu项目管理命令:"
	@echo "  dev          - 启动开发环境"
	@echo "  build        - 构建前后端项目"
	@echo "  clean        - 清理构建文件"
	@echo "  docker-build - 构建Docker镜像"
	@echo "  docker-up    - 启动Docker服务"
	@echo "  docker-down  - 停止Docker服务"
	@echo "  docker-logs  - 查看Docker日志"
	@echo "  test         - 运行测试"
	@echo "  lint         - 代码检查"
	@echo "  format       - 代码格式化"
	@echo "  install-deps - 安装依赖"

# 开发环境
dev:
	@echo "启动开发环境..."
	@make install-deps
	@echo "启动后端服务..."
	@cd backend && go run cmd/main.go &
	@echo "启动前端开发服务器..."
	@cd frontend && npm run dev

# 安装依赖
install-deps:
	@echo "安装Go依赖..."
	@cd backend && go mod download
	@echo "安装Node.js依赖..."
	@cd frontend && npm install

# 构建项目
build: build-frontend build-backend

build-frontend:
	@echo "构建前端项目..."
	@cd frontend && npm run build

build-backend:
	@echo "构建后端项目..."
	@cd backend && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/main ./cmd/main.go

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -rf frontend/dist
	@rm -rf backend/bin
	@rm -rf backend/tmp

# Docker相关命令
docker-build:
	@echo "构建Docker镜像..."
	@docker compose build

docker-up:
	@echo "启动Docker服务..."
	@docker compose up -d
	@echo "服务已启动，访问 http://localhost"

docker-down:
	@echo "停止Docker服务..."
	@docker compose down

docker-logs:
	@echo "查看Docker日志..."
	@docker compose logs -f

docker-restart:
	@echo "重启Docker服务..."
	@make docker-down
	@make docker-up

# 测试
test: test-backend test-frontend

test-backend:
	@echo "运行后端测试..."
	@cd backend && go test -v ./...

test-frontend:
	@echo "运行前端测试..."
	@cd frontend && npm run test

# 代码检查
lint: lint-backend lint-frontend

lint-backend:
	@echo "后端代码检查..."
	@cd backend && golangci-lint run

lint-frontend:
	@echo "前端代码检查..."
	@cd frontend && npm run lint

# 代码格式化
format: format-backend format-frontend

format-backend:
	@echo "格式化后端代码..."
	@cd backend && go fmt ./...
	@cd backend && goimports -w .

format-frontend:
	@echo "格式化前端代码..."
	@cd frontend && npm run format

# 数据库相关
db-migrate:
	@echo "运行数据库迁移..."
	@cd backend && go run cmd/migrate/main.go

db-seed:
	@echo "填充测试数据..."
	@cd backend && go run cmd/seed/main.go

db-reset:
	@echo "重置SQLite数据库..."
	@docker compose exec app rm -f /app/data/lingshu.db
	@docker compose exec app sqlite3 /app/data/lingshu.db < /app/scripts/init.sql

# 生产部署
deploy:
	@echo "部署到生产环境..."
	@make clean
	@make build
	@make docker-build
	@make docker-up

# 监控和日志
monitor:
	@echo "监控系统状态..."
	@docker compose ps
	@docker stats

logs-app:
	@docker compose logs -f app

logs-nginx:
	@docker compose logs -f nginx

# 备份和恢复
backup:
	@echo "备份SQLite数据库..."
	@mkdir -p backups
	@docker compose exec app sqlite3 /app/data/lingshu.db ".backup backups/lingshu_$(shell date +%Y%m%d_%H%M%S).db"

restore:
	@echo "恢复SQLite数据库..."
	@read -p "请输入备份文件路径: " backup_file; \
	docker compose exec app sqlite3 /app/data/lingshu.db ".restore $$backup_file"

# 性能测试
perf-test:
	@echo "运行性能测试..."
	@cd backend && go test -bench=. -benchmem ./...

# 安全扫描
security-scan:
	@echo "运行安全扫描..."
	@cd backend && gosec ./...
	@cd frontend && npm audit

# 更新依赖
update-deps:
	@echo "更新Go依赖..."
	@cd backend && go get -u ./...
	@cd backend && go mod tidy
	@echo "更新Node.js依赖..."
	@cd frontend && npm update