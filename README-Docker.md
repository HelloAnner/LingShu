# LingShu Docker 部署指南

## 快速开始

### 1. 环境准备

确保您的系统已安装：
- Docker (版本 20.10+)
- Docker Compose (版本 2.0+)

### 2. 配置环境变量

复制环境变量模板文件：
```bash
cp .env.example .env
```

编辑 `.env` 文件，配置必要的环境变量：
```bash
# LLM API配置（必需）
LLM_API_KEY=your-actual-api-key
LLM_BASE_URL=https://api.openai.com/v1

# 邮件配置（可选）
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
```

### 3. 启动服务

使用 Docker Compose 启动所有服务：
```bash
# 构建并启动所有服务
docker compose up -d

# 查看服务状态
docker compose ps

# 查看日志
docker compose logs -f
```

### 4. 访问应用

- **Web界面**: http://localhost
- **API接口**: http://localhost/api
- **健康检查**: http://localhost/health

默认管理员账户：
- 用户名: `admin`
- 密码: `admin123`

## 服务架构

### 服务组件

- **lingshu-app**: 主应用服务（Go后端 + Vue前端 + SQLite数据库）
- **lingshu-nginx**: Nginx 反向代理

### 端口映射

- `80`: Nginx HTTP 服务
- `443`: Nginx HTTPS 服务（需配置SSL证书）
- `8080`: 应用服务（内部）

### 数据持久化

- `app_data`: SQLite 数据库目录
- `app_storage`: 应用存储目录

## 常用命令

### 服务管理

```bash
# 启动服务
docker compose up -d

# 停止服务
docker compose down

# 重启服务
docker compose restart

# 重新构建并启动
docker compose up -d --build

# 查看服务状态
docker compose ps

# 查看实时日志
docker compose logs -f [service_name]
```

### 数据库管理

```bash
# 连接到SQLite数据库
docker compose exec app sqlite3 /app/data/lingshu.db

# 备份数据库
docker compose exec app sqlite3 /app/data/lingshu.db ".backup backup.db"

# 恢复数据库
docker compose exec app sqlite3 /app/data/lingshu.db ".restore backup.db"
```

### 应用管理

```bash
# 进入应用容器
docker compose exec app sh

# 查看应用日志
docker compose logs -f app

# 重启应用服务
docker compose restart app
```

## 生产环境配置

### 1. 安全配置

修改 `docker-compose.yml` 中的默认配置：
```yaml
environment:
  JWT_SECRET: your-super-secure-jwt-secret
  LLM_API_KEY: your-actual-llm-api-key
```

### 2. SSL证书配置

1. 将SSL证书文件放置在 `nginx/ssl/` 目录下：
   - `cert.pem`: 证书文件
   - `key.pem`: 私钥文件

2. 取消注释 `nginx/nginx.conf` 中的HTTPS配置部分

3. 重启Nginx服务：
```bash
docker compose restart nginx
```

### 3. 性能优化

- 优化SQLite配置（WAL模式、缓存大小等）
- 优化Nginx缓存设置
- 设置合适的资源限制
- 配置应用日志级别

## 故障排除

### 常见问题

1. **服务启动失败**
   ```bash
   # 查看详细错误信息
   docker compose logs [service_name]
   ```

2. **数据库连接失败**
   - 检查SQLite数据库文件是否存在
   - 验证数据库文件权限
   - 确认数据目录挂载正常

3. **应用无法访问**
   - 检查端口是否被占用
   - 验证防火墙设置
   - 查看Nginx配置是否正确

### 日志查看

```bash
# 查看所有服务日志
docker compose logs

# 查看特定服务日志
docker compose logs app
docker compose logs nginx

# 实时跟踪日志
docker compose logs -f --tail=100
```

## 更新升级

```bash
# 拉取最新代码
git pull

# 重新构建并启动
docker compose down
docker compose up -d --build

# 清理旧镜像（可选）
docker image prune -f
```

## 备份与恢复

### 数据备份

```bash
# 创建备份脚本
#!/bin/bash
BACKUP_DIR="./backups/$(date +%Y%m%d_%H%M%S)"
mkdir -p $BACKUP_DIR

# 备份SQLite数据库
docker compose exec app sqlite3 /app/data/lingshu.db ".backup $BACKUP_DIR/lingshu.db"

# 备份应用数据
docker cp lingshu-app:/app/storage $BACKUP_DIR/storage
```

### 数据恢复

```bash
# 恢复SQLite数据库
docker compose exec app sqlite3 /app/data/lingshu.db ".restore backup/lingshu.db"

# 恢复应用数据
docker cp backup/storage lingshu-app:/app/
```

## 监控与维护

### 健康检查

所有服务都配置了健康检查，可以通过以下方式查看：
```bash
docker compose ps
```

### 资源监控

```bash
# 查看容器资源使用情况
docker stats

# 查看磁盘使用情况
docker system df
```

## 支持

如果您在部署过程中遇到问题，请：

1. 查看本文档的故障排除部分
2. 检查项目的 GitHub Issues
3. 提交新的 Issue 并附上详细的错误信息和日志

---

**注意**: 在生产环境中使用前，请务必修改所有默认密码和密钥，并根据实际需求调整配置参数。