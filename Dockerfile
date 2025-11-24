# 阶段 1: 构建
FROM golang:1.25-alpine AS builder
LABEL stage="builder"

# 设置 Go 模块代理
ENV GOPROXY=https://goproxy.cn,direct

WORKDIR /app

# 安装 git (swag 依赖)
RUN apk add --no-cache git

# 复制 go mod 文件并下载依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 生成 Swagger docs (如果需要)
# RUN swag init -g ./cmd/app/main.go

# 构建应用 (基于 LionChat/Dockerfile)
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/app

# 阶段 2: 运行
FROM alpine:latest

# 安装基础依赖 (基于 LionChat/Dockerfile)
RUN apk --no-cache add ca-certificates tzdata

# 设置时区
RUN cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && echo "Asia/Shanghai" > /etc/timezone

# 创建非 root 用户 (基于 LionChat/Dockerfile)
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .

# 复制配置文件 (精简)
COPY --from=builder /app/config ./config

# 创建日志目录并设置权限 (基于 LionChat/Dockerfile)
RUN mkdir -p /app/logs/server && \
    chown -R appuser:appgroup /app && \
    chmod -R 755 /app && \
    chmod -R 777 /app/logs

# 切换到非 root 用户
USER appuser

# 暴露端口
EXPOSE 9922

# 设置环境变量 (基于 LionChat/Dockerfile)
ENV GIN_MODE=release
ENV APP_ENV=prod
ENV CONFIG_PATH=./config/config.prod.yaml

# 运行应用
CMD ["./main"]