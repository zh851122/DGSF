package middleware

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// CircuitState 熔断器状态
type CircuitState int

const (
	StateClosed CircuitState = iota    // 关闭状态：正常请求
	StateOpen                         // 打开状态：拒绝所有请求
	StateHalfOpen                     // 半开状态：尝试部分请求
)

// CircuitBreaker 熔断器接口
type CircuitBreaker interface {
	Execute(ctx context.Context, req func() (interface{}, error)) (interface{}, error)
	GetState() CircuitState
}

// CircuitBreakerConfig 熔断器配置
type CircuitBreakerConfig struct {
	FailureThreshold uint          // 失败阈值
	SuccessThreshold uint          // 成功阈值
	Timeout          time.Duration // 熔断超时时间
	WindowSize       time.Duration // 统计窗口大小
}

// DefaultCircuitBreakerConfig 默认熔断器配置
func DefaultCircuitBreakerConfig() *CircuitBreakerConfig {
	return &CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 3,
		Timeout:          30 * time.Second,
		WindowSize:       60 * time.Second,
	}
}

// circuitBreaker 熔断器实现
type circuitBreaker struct {
	config        *CircuitBreakerConfig
	state         CircuitState
	failures      uint
	successes     uint
	lastFailure   time.Time
	stateMutex    sync.RWMutex
	metrics       *metricsWindow
}

// metricsWindow 指标窗口
type metricsWindow struct {
	requests   uint
	failures   uint
	windowSize time.Duration
	startTime  time.Time
}

// NewCircuitBreaker 创建熔断器
func NewCircuitBreaker(config *CircuitBreakerConfig) CircuitBreaker {
	if config == nil {
		config = DefaultCircuitBreakerConfig()
	}

	return &circuitBreaker{
		config:  config,
		state:   StateClosed,
		metrics: newMetricsWindow(config.WindowSize),
	}
}

// newMetricsWindow 创建指标窗口
func newMetricsWindow(windowSize time.Duration) *metricsWindow {
	return &metricsWindow{
		windowSize: windowSize,
		startTime:  time.Now(),
	}
}

// Execute 执行请求，受熔断器保护
func (cb *circuitBreaker) Execute(ctx context.Context, req func() (interface{}, error)) (interface{}, error) {
	if !cb.allowRequest() {
		return nil, fmt.Errorf("circuit breaker is open")
	}

	start := time.Now()
	result, err := req()
	duration := time.Since(start)

	cb.recordResult(err == nil, duration)

	return result, err
}

// allowRequest 检查是否允许请求
func (cb *circuitBreaker) allowRequest() bool {
	cb.stateMutex.RLock()
	defer cb.stateMutex.RUnlock()

	switch cb.state {
	case StateClosed:
		return true
	case StateOpen:
		// 检查是否应该进入半开状态
		if time.Since(cb.lastFailure) > cb.config.Timeout {
			cb.stateMutex.RUnlock()
			cb.stateMutex.Lock()
			if cb.state == StateOpen {
				cb.state = StateHalfOpen
				cb.successes = 0
			}
			cb.stateMutex.Unlock()
			cb.stateMutex.RLock()
			return cb.state == StateHalfOpen
		}
		return false
	case StateHalfOpen:
		return true
	default:
		return false
	}
}

// recordResult 记录请求结果
func (cb *circuitBreaker) recordResult(success bool, duration time.Duration) {
	cb.stateMutex.Lock()
	defer cb.stateMutex.Unlock()

	cb.metrics.record(success)

	if success {
		cb.onSuccess()
	} else {
		cb.onFailure()
	}
}

// onSuccess 处理成功请求
func (cb *circuitBreaker) onSuccess() {
	switch cb.state {
	case StateClosed:
		// 在关闭状态下，重置失败计数
		cb.failures = 0
	case StateHalfOpen:
		cb.successes++
		if cb.successes >= cb.config.SuccessThreshold {
			cb.state = StateClosed
			cb.failures = 0
			cb.successes = 0
		}
	}
}

// onFailure 处理失败请求
func (cb *circuitBreaker) onFailure() {
	cb.failures++
	cb.lastFailure = time.Now()

	switch cb.state {
	case StateClosed:
		if cb.failures >= cb.config.FailureThreshold {
			cb.state = StateOpen
		}
	case StateHalfOpen:
		cb.state = StateOpen
	}
}

// GetState 获取当前状态
func (cb *circuitBreaker) GetState() CircuitState {
	cb.stateMutex.RLock()
	defer cb.stateMutex.RUnlock()
	return cb.state
}

// record 记录指标
func (mw *metricsWindow) record(success bool) {
	mw.requests++
	if !success {
		mw.failures++
	}

	// 检查是否需要重置窗口
	if time.Since(mw.startTime) > mw.windowSize {
		mw.reset()
	}
}

// reset 重置指标窗口
func (mw *metricsWindow) reset() {
	mw.requests = 0
	mw.failures = 0
	mw.startTime = time.Now()
}

// FailureRate 获取失败率
func (mw *metricsWindow) FailureRate() float64 {
	if mw.requests == 0 {
		return 0
	}
	return float64(mw.failures) / float64(mw.requests)
}