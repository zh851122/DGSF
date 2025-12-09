package core

import (
	"time"
)

// ServerConfig 服务器配置
type ServerConfig struct {
	Name        string        `yaml:"name" json:"name"`
	Host        string        `yaml:"host" json:"host"`
	Port        int           `yaml:"port" json:"port"`
	Region      string        `yaml:"region" json:"region"`
	Environment string        `yaml:"environment" json:"environment"`
	MaxConn     int           `yaml:"max_conn" json:"max_conn"`
	ReadTimeout time.Duration `yaml:"read_timeout" json:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout" json:"write_timeout"`
	IdleTimeout time.Duration `yaml:"idle_timeout" json:"idle_timeout"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Addr     string `yaml:"addr" json:"addr"`
	Password string `yaml:"password" json:"password"`
	DB       int    `yaml:"db" json:"db"`
	PoolSize int    `yaml:"pool_size" json:"pool_size"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	DSN             string        `yaml:"dsn" json:"dsn"`
	MaxOpenConns    int           `yaml:"max_open_conns" json:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns" json:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" json:"conn_max_lifetime"`
}

// DiscoveryConfig 服务发现配置
type DiscoveryConfig struct {
	Type     string   `yaml:"type" json:"type"` // consul, etcd
	Endpoints []string `yaml:"endpoints" json:"endpoints"`
	Timeout  time.Duration `yaml:"timeout" json:"timeout"`
}

// GlobalConfig 全局配置
type GlobalConfig struct {
	Server    ServerConfig    `yaml:"server" json:"server"`
	Redis     RedisConfig     `yaml:"redis" json:"redis"`
	Database  DatabaseConfig  `yaml:"database" json:"database"`
	Discovery DiscoveryConfig `yaml:"discovery" json:"discovery"`
	
	// 性能相关配置
	GoMaxProcs int `yaml:"go_max_procs" json:"go_max_procs"`
	GCPercent  int `yaml:"gc_percent" json:"gc_percent"`
}

// DefaultConfig 默认配置
func DefaultConfig() *GlobalConfig {
	return &GlobalConfig{
		Server: ServerConfig{
			Name:        "dgsf-server",
			Host:        "0.0.0.0",
			Port:        8080,
			Region:      "default",
			Environment: "development",
			MaxConn:     10000,
			ReadTimeout: 30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout: 300 * time.Second,
		},
		Redis: RedisConfig{
			Addr:     "localhost:6379",
			Password: "",
			DB:       0,
			PoolSize: 100,
		},
		Database: DatabaseConfig{
			DSN:             "user:pass@tcp(localhost:3306)/dgsf",
			MaxOpenConns:    100,
			MaxIdleConns:    20,
			ConnMaxLifetime: time.Hour,
		},
		Discovery: DiscoveryConfig{
			Type:      "consul",
			Endpoints: []string{"localhost:8500"},
			Timeout:   5 * time.Second,
		},
		GoMaxProcs: 0, // 0表示使用默认值
		GCPercent:  100,
	}
}