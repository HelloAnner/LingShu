# 多阶段构建
# 阶段1: 构建前端
FROM node:18-alpine AS frontend-builder

WORKDIR /app/frontend

# 复制前端依赖文件
COPY frontend/package*.json ./

# 安装前端依赖
RUN npm ci --only=production

# 复制前端源码
COPY frontend/ ./

# 构建前端
RUN npm run build

# 阶段2: 构建后端
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app

# 安装git和gcc（SQLite需要CGO支持）
RUN apk add --no-cache git gcc musl-dev sqlite-dev

# 复制go mod文件
COPY backend/go.mod backend/go.sum ./

# 下载依赖
RUN go mod download

# 复制后端源码
COPY backend/ ./

# 构建后端应用（启用CGO以支持SQLite）
RUN CGO_ENABLED=1 GOOS=linux go build -a -o main ./cmd/main.go

# 阶段3: 最终镜像
FROM alpine:latest

# 安装必要的包（包括SQLite）
RUN apk --no-cache add ca-certificates tzdata sqlite

WORKDIR /root/

# 从构建阶段复制文件
COPY --from=backend-builder /app/main .
COPY --from=frontend-builder /app/frontend/dist ./static

# 创建存储和数据目录
RUN mkdir -p ./storage ./data

# 设置时区
ENV TZ=Asia/Shanghai

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["./main"]