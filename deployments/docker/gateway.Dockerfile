# 构建阶段
FROM golang:1.21-alpine AS builder

# 安装必要的构建工具
RUN apk add --no-cache git make

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建网关应用
RUN go build -o bin/dgsf-gateway ./cmd/gateway

# 运行阶段
FROM alpine:3.18

# 安装必要的运行时依赖
RUN apk add --no-cache ca-certificates tzdata curl

# 设置时区
ENV TZ=Asia/Shanghai

# 创建非root用户
RUN adduser -D -g '' dgsf

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/bin/dgsf-gateway .

# 复制配置文件
COPY configs/gateway.yaml ./configs/

# 设置文件权限
RUN chown -R dgsf:dgsf /app
USER dgsf

# 暴露端口
EXPOSE 8081 9091

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8081/health || exit 1

# 启动命令
CMD ["./dgsf-gateway", "-config", "configs/gateway.yaml"]