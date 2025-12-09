package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/yourname/dgsf/internal/core"
	"github.com/yourname/dgsf/internal/discovery"
	"github.com/yourname/dgsf/internal/middleware"
	"github.com/yourname/dgsf/internal/network"
)

var (
	configPath = flag.String("config", "configs/server.yaml", "config file path")
)

func main() {
	flag.Parse()

	// 加载配置
	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	initLogging(config)

	logrus.Info("Starting DGSF Server...")

	// 初始化服务发现
	discoverySvc, err := discovery.NewConsulDiscovery("localhost:8500")
	if err != nil {
		logrus.Warnf("Failed to init discovery: %v", err)
	} else {
		defer discoverySvc.Close()
		logrus.Info("Discovery service initialized")
	}

	// 初始化熔断器
	circuitBreaker := middleware.NewCircuitBreaker(nil)
	logrus.Info("Circuit breaker initialized")

	// 启动HTTP服务器
	startHTTPServer(config)

	// 启动网络服务器
	startNetworkServer(config, circuitBreaker)

	logrus.Info("DGSF Server started successfully")
	
	// 保持程序运行
	select {}
}

// loadConfig 加载配置
func loadConfig(path string) (*core.GlobalConfig, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		logrus.Warnf("Config file %s not found, using default config", path)
		return core.DefaultConfig(), nil
	}

	// TODO: 实现YAML配置加载
	return core.DefaultConfig(), nil
}

// initLogging 初始化日志
func initLogging(config *core.GlobalConfig) {
	level, err := logrus.ParseLevel(config.Server.Environment)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)
	logrus.SetFormatter(&logrus.JSONFormatter{})
}

// startHTTPServer 启动HTTP服务器
func startHTTPServer(config *core.GlobalConfig) {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/ready", readyHandler)
	http.HandleFunc("/metrics", metricsHandler)

	addr := fmt.Sprintf(":%d", config.Server.Port)
	go func() {
		logrus.Infof("HTTP server listening on %s", addr)
		if err := http.ListenAndServe(addr, nil); err != nil {
			logrus.Fatalf("HTTP server failed: %v", err)
		}
	}()
}

// startNetworkServer 启动网络服务器
func startNetworkServer(config *core.GlobalConfig, cb middleware.CircuitBreaker) {
	serverConfig := &network.Config{
		Network:      "tcp",
		Address:      fmt.Sprintf(":%d", config.Server.Port+1000),
		MaxConn:      config.Server.MaxConn,
		ReadTimeout:  config.Server.ReadTimeout,
		WriteTimeout: config.Server.WriteTimeout,
	}

	handler := &exampleMessageHandler{circuitBreaker: cb}
	server := network.NewTCPServer(serverConfig, handler)

	go func() {
		if err := server.Start(); err != nil {
			logrus.Fatalf("Network server failed: %v", err)
		}
	}()
}

// HTTP handlers
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "healthy"}`))
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ready"}`))
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: 实现Prometheus指标端点
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"metrics": "not implemented"}`))
}

// exampleMessageHandler 示例消息处理器
type exampleMessageHandler struct {
	circuitBreaker middleware.CircuitBreaker
}

func (h *exampleMessageHandler) HandleMessage(conn network.Connection, data []byte) error {
	logrus.Infof("Received message from %s: %s", conn.RemoteAddr(), string(data))
	
	// 在这里处理业务逻辑
	response := []byte("Message received")
	return conn.Send(response)
}

func (h *exampleMessageHandler) OnConnect(conn network.Connection) {
	logrus.Infof("Client connected: %s", conn.RemoteAddr())
}

func (h *exampleMessageHandler) OnDisconnect(conn network.Connection) {
	logrus.Infof("Client disconnected: %s", conn.RemoteAddr())
}