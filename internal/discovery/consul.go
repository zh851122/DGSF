package discovery

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/hashicorp/consul/api"
)

// ServiceInfo 服务信息
type ServiceInfo struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Address string            `json:"address"`
	Port    int               `json:"port"`
	Tags    []string          `json:"tags"`
	Meta    map[string]string `json:"meta"`
}

// Discovery 服务发现接口
type Discovery interface {
	Register(service *ServiceInfo, ttl time.Duration) error
	Deregister(serviceID string) error
	Discover(serviceName string, tag string) ([]*ServiceInfo, error)
	Watch(serviceName string, tag string, callback func([]*ServiceInfo)) error
	Close() error
}

// ConsulDiscovery Consul服务发现实现
type ConsulDiscovery struct {
	client  *api.Client
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewConsulDiscovery 创建Consul发现服务
func NewConsulDiscovery(address string) (Discovery, error) {
	config := api.DefaultConfig()
	config.Address = address
	
	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consul client: %v", err)
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	return &ConsulDiscovery{
		client: client,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

// Register 注册服务
func (d *ConsulDiscovery) Register(service *ServiceInfo, ttl time.Duration) error {
	registration := &api.AgentServiceRegistration{
		ID:      service.ID,
		Name:    service.Name,
		Address: service.Address,
		Port:    service.Port,
		Tags:    service.Tags,
		Meta:    service.Meta,
		Check: &api.AgentServiceCheck{
			TTL:                            ttl.String(),
			DeregisterCriticalServiceAfter: "1m",
		},
	}
	
	if err := d.client.Agent().ServiceRegister(registration); err != nil {
		return fmt.Errorf("failed to register service: %v", err)
	}
	
	// 启动健康检查心跳
	go d.heartbeat(service.ID, ttl)
	
	return nil
}

// heartbeat 健康检查心跳
func (d *ConsulDiscovery) heartbeat(serviceID string, ttl time.Duration) {
	ticker := time.NewTicker(ttl / 2)
	defer ticker.Stop()
	
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			if err := d.client.Agent().PassTTL("service:"+serviceID, ""); err != nil {
				log.Printf("Failed to send heartbeat for service %s: %v", serviceID, err)
			}
		}
	}
}

// Deregister 注销服务
func (d *ConsulDiscovery) Deregister(serviceID string) error {
	return d.client.Agent().ServiceDeregister(serviceID)
}

// Discover 发现服务
func (d *ConsulDiscovery) Discover(serviceName string, tag string) ([]*ServiceInfo, error) {
	services, _, err := d.client.Health().Service(serviceName, tag, true, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to discover service %s: %v", serviceName, err)
	}
	
	var result []*ServiceInfo
	for _, service := range services {
		result = append(result, &ServiceInfo{
			ID:      service.Service.ID,
			Name:    service.Service.Service,
			Address: service.Service.Address,
			Port:    service.Service.Port,
			Tags:    service.Service.Tags,
			Meta:    service.Service.Meta,
		})
	}
	
	return result, nil
}

// Watch 监听服务变化
func (d *ConsulDiscovery) Watch(serviceName string, tag string, callback func([]*ServiceInfo)) error {
	go d.watchService(serviceName, tag, callback)
	return nil
}

// watchService 监听服务变化
func (d *ConsulDiscovery) watchService(serviceName string, tag string, callback func([]*ServiceInfo)) {
	var lastIndex uint64
	
	for {
		select {
		case <-d.ctx.Done():
			return
		default:
			services, meta, err := d.client.Health().Service(serviceName, tag, true, &api.QueryOptions{
				WaitIndex: lastIndex,
			})
			
			if err != nil {
				log.Printf("Watch service %s error: %v", serviceName, err)
				time.Sleep(5 * time.Second)
				continue
			}
			
			if meta.LastIndex != lastIndex {
				lastIndex = meta.LastIndex
				
				var serviceInfos []*ServiceInfo
				for _, service := range services {
					serviceInfos = append(serviceInfos, &ServiceInfo{
						ID:      service.Service.ID,
						Name:    service.Service.Service,
						Address: service.Service.Address,
						Port:    service.Service.Port,
						Tags:    service.Service.Tags,
						Meta:    service.Service.Meta,
					})
				}
				
				callback(serviceInfos)
			}
		}
	}
}

// Close 关闭发现服务
func (d *ConsulDiscovery) Close() error {
	d.cancel()
	return nil
}

// GetLocalIP 获取本地IP
func GetLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}
	
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String(), nil
			}
		}
	}
	
	return "", fmt.Errorf("no local IP found")
}