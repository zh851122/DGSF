# DGSF 快速入门指南

## 环境要求

- Go 1.21+
- Docker 20.10+
- Kubernetes 1.24+ (可选)
- Redis 6.0+ (可选)
- Consul 1.15+ (可选)

## 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/yourname/dgsf.git
cd dgsf
```

### 2. 安装依赖

```bash
go mod download
```

### 3. 构建项目

```bash
make build
```

### 4. 运行示例服务器

```bash
./bin/dgsf-server
```

### 5. 测试连接

```bash
# 测试HTTP健康检查
curl http://localhost:8080/health

# 测试网络服务器 (使用telnet或nc)
echo "test message" | nc localhost 9080
```

## 开发环境设置

### 使用Docker Compose启动依赖服务

创建 `docker-compose.yml` 文件：

```yaml
version: '3.8'
services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data

  consul:
    image: consul:1.15
    ports:
      - "8500:8500"
    command: consul agent -dev -client=0.0.0.0

  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./deployments/monitoring/prometheus.yaml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus

volumes:
  redis_data:
  prometheus_data:
```

启动服务：

```bash
docker-compose up -d
```

## 配置说明

### 服务器配置

编辑 `configs/server.yaml` 文件：

```yaml
server:
  name: "dgsf-server"
  host: "0.0.0.0"
  port: 8080
  region: "us-west"
  environment: "development"
  max_conn: 10000
```

### 环境变量配置

支持通过环境变量覆盖配置：

```bash
export DGSF_SERVER_PORT=8080
export DGSF_REDIS_ADDR=localhost:6379
export DGSF_ENVIRONMENT=production
```

## 核心功能演示

### 1. 服务发现示例

```go
// 创建Consul服务发现
discovery, err := discovery.NewConsulDiscovery("localhost:8500")
if err != nil {
    log.Fatal(err)
}

// 注册服务
service := &discovery.ServiceInfo{
    ID:      "server-1",
    Name:    "dgsf-server",
    Address: "localhost",
    Port:    8080,
}

err = discovery.Register(service, 30*time.Second)
```

### 2. 分布式锁示例

```go
// 创建Redis分布式锁
lock := consistency.NewRedisLock(redisClient)

// 获取锁
locked, err := lock.Lock(ctx, "resource-key", 30*time.Second)
if locked {
    defer lock.Unlock(ctx, "resource-key")
    // 执行临界区代码
}
```

### 3. 熔断器示例

```go
// 创建熔断器
cb := middleware.NewCircuitBreaker(nil)

// 使用熔断器保护操作
result, err := cb.Execute(ctx, func() (interface{}, error) {
    return someRiskyOperation()
})
```

## 监控和指标

### Prometheus指标

服务器自动暴露Prometheus指标：

- `http_requests_total`: HTTP请求总数
- `http_request_duration_seconds`: 请求耗时分布
- `circuit_breaker_state`: 熔断器状态
- `go_goroutines`: Goroutine数量
- `process_cpu_seconds_total`: CPU使用情况

### 健康检查端点

- `GET /health`: 服务健康状态
- `GET /ready`: 服务就绪状态
- `GET /metrics`: Prometheus指标

## 部署到Kubernetes

### 1. 创建命名空间

```bash
kubectl create namespace dgsf-dev
```

### 2. 部署应用

```bash
kubectl apply -f deployments/kubernetes/dev/
```

### 3. 检查部署状态

```bash
kubectl get pods -n dgsf-dev
kubectl get services -n dgsf-dev
```

## 性能测试

### 使用wrk进行压力测试

```bash
# 测试HTTP接口
wrk -t12 -c400 -d30s http://localhost:8080/health

# 测试网络吞吐量
# 需要编写专门的测试客户端
```

## 故障排除

### 常见问题

1. **端口冲突**: 检查8080和9080端口是否被占用
2. **依赖服务连接失败**: 确保Redis、Consul等服务正常运行
3. **权限问题**: 确保有足够的权限绑定端口

### 日志查看

```bash
# 查看服务器日志
./bin/dgsf-server 2>&1 | tee server.log

# 使用journalctl (systemd)
journalctl -u dgsf-server -f
```

## 下一步

- 阅读[架构设计文档](architecture.md)了解系统设计
- 查看[API文档](api.md)了解详细接口
- 探索[部署指南](deployment.md)了解生产环境部署