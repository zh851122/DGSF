package network

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// Server 网络服务器接口
type Server interface {
	Start() error
	Stop() error
	GetConnections() int
	Broadcast(data []byte) error
}

// Connection 连接接口
type Connection interface {
	ID() string
	RemoteAddr() net.Addr
	Send(data []byte) error
	Close() error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
}

// MessageHandler 消息处理器接口
type MessageHandler interface {
	HandleMessage(conn Connection, data []byte) error
	OnConnect(conn Connection)
	OnDisconnect(conn Connection)
}

// TCPServer TCP服务器实现
type TCPServer struct {
	config     *Config
	listener   net.Listener
	handler    MessageHandler
	connections map[string]Connection
	mu         sync.RWMutex
	stopChan   chan struct{}
}

// Config 服务器配置
type Config struct {
	Network     string
	Address     string
	MaxConn     int
	ReadTimeout time.Duration
	WriteTimeout time.Duration
}

// NewTCPServer 创建TCP服务器
func NewTCPServer(config *Config, handler MessageHandler) *TCPServer {
	return &TCPServer{
		config:      config,
		handler:     handler,
		connections: make(map[string]Connection),
		stopChan:    make(chan struct{}),
	}
}

// Start 启动服务器
func (s *TCPServer) Start() error {
	listener, err := net.Listen(s.config.Network, s.config.Address)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}
	s.listener = listener

	logrus.Infof("Server started on %s", s.config.Address)

	go s.acceptConnections()

	return nil
}

// Stop 停止服务器
func (s *TCPServer) Stop() error {
	close(s.stopChan)
	
	if s.listener != nil {
		if err := s.listener.Close(); err != nil {
			return err
		}
	}

	// 关闭所有连接
	s.mu.Lock()
	for _, conn := range s.connections {
		conn.Close()
	}
	s.connections = make(map[string]Connection)
	s.mu.Unlock()

	return nil
}

// acceptConnections 接受连接
func (s *TCPServer) acceptConnections() {
	for {
		select {
		case <-s.stopChan:
			return
		default:
			conn, err := s.listener.Accept()
			if err != nil {
				if opErr, ok := err.(*net.OpError); ok && opErr.Timeout() {
					continue
				}
				logrus.Errorf("Accept error: %v", err)
				continue
			}

			go s.handleConnection(conn)
		}
	}
}

// handleConnection 处理连接
func (s *TCPServer) handleConnection(conn net.Conn) {
	tcpConn := NewTCPConnection(conn, s.config)
	
	s.mu.Lock()
	if len(s.connections) >= s.config.MaxConn {
		s.mu.Unlock()
		conn.Close()
		logrus.Warn("Max connections reached")
		return
	}
	s.connections[tcpConn.ID()] = tcpConn
	s.mu.Unlock()

	// 调用连接建立回调
	if s.handler != nil {
		s.handler.OnConnect(tcpConn)
	}

	defer func() {
		s.mu.Lock()
		delete(s.connections, tcpConn.ID())
		s.mu.Unlock()

		if s.handler != nil {
			s.handler.OnDisconnect(tcpConn)
		}
		tcpConn.Close()
	}()

	// 读取循环
	buffer := make([]byte, 4096)
	for {
		select {
		case <-s.stopChan:
			return
		default:
			if err := conn.SetReadDeadline(time.Now().Add(s.config.ReadTimeout)); err != nil {
				logrus.Errorf("Set read deadline error: %v", err)
				return
			}

			n, err := conn.Read(buffer)
			if err != nil {
				if opErr, ok := err.(*net.OpError); ok && opErr.Timeout() {
					continue
				}
				logrus.Debugf("Connection closed: %v", err)
				return
			}

			if s.handler != nil {
				if err := s.handler.HandleMessage(tcpConn, buffer[:n]); err != nil {
					logrus.Errorf("Handle message error: %v", err)
				}
			}
		}
	}
}

// GetConnections 获取当前连接数
func (s *TCPServer) GetConnections() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.connections)
}

// Broadcast 广播消息
func (s *TCPServer) Broadcast(data []byte) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var errs []error
	for _, conn := range s.connections {
		if err := conn.Send(data); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("broadcast errors: %v", errs)
	}
	return nil
}