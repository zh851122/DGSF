package main

import (
	"context"
	"fmt"
	"time"

	"github.com/yourname/dgsf/internal/discovery"
	"github.com/yourname/dgsf/internal/middleware"
)

func main() {
	fmt.Println("DGSF Framework Example")
	fmt.Println("=====================")

	// 示例1: 服务发现
	exampleServiceDiscovery()

	// 示例2: 熔断器
	exampleCircuitBreaker()

	fmt.Println("All examples completed!")
}

// exampleServiceDiscovery 服务发现示例
func exampleServiceDiscovery() {
	fmt.Println("\n1. Service Discovery Example")
	fmt.Println("---------------------------")

	// 创建服务发现客户端
	discoverySvc, err := discovery.NewConsulDiscovery("localhost:8500")
	if err != nil {
		fmt.Printf("Failed to create discovery client: %v\n", err)
		fmt.Println("Note: Make sure Consul is running on localhost:8500")
		return
	}
	defer discoverySvc.Close()

	// 发现服务
	services, err := discoverySvc.Discover("dgsf-server", "")
	if err != nil {
		fmt.Printf("Failed to discover services: %v\n", err)
		return
	}

	fmt.Printf("Discovered %d services:\n", len(services))
	for i, svc := range services {
		fmt.Printf("  %d. %s @ %s:%d\n", i+1, svc.Name, svc.Address, svc.Port)
	}
}

// exampleCircuitBreaker 熔断器示例
func exampleCircuitBreaker() {
	fmt.Println("\n2. Circuit Breaker Example")
	fmt.Println("-------------------------")

	// 创建熔断器
	cb := middleware.NewCircuitBreaker(nil)

	// 模拟成功和失败的请求
	fmt.Println("Testing circuit breaker with successful requests:")
	for i := 0; i < 5; i++ {
		result, err := cb.Execute(context.Background(), func() (interface{}, error) {
			// 模拟成功操作
			time.Sleep(100 * time.Millisecond)
			return "success", nil
		})
		fmt.Printf("  Request %d: result=%s, err=%v\n", i+1, result, err)
	}

	fmt.Println("\nTesting circuit breaker with failing requests:")
	for i := 0; i < 5; i++ {
		result, err := cb.Execute(context.Background(), func() (interface{}, error) {
			// 模拟失败操作
			time.Sleep(100 * time.Millisecond)
			return nil, fmt.Errorf("operation failed")
		})
		fmt.Printf("  Request %d: result=%v, err=%v\n", i+1, result, err)
	}

	// 检查熔断器状态
	state := cb.GetState()
	var stateStr string
	switch state {
	case middleware.StateClosed:
		stateStr = "Closed"
	case middleware.StateOpen:
		stateStr = "Open"
	case middleware.StateHalfOpen:
		stateStr = "HalfOpen"
	}
	fmt.Printf("Circuit breaker state: %s\n", stateStr)
}
