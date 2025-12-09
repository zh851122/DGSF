package network

import (
	"fmt"
	"net"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// TCPConnection TCP连接实现
type TCPConnection struct {
	id         string
	conn       net.Conn
	config     *Config
	isClosed   atomic.Bool
}

// NewTCPConnection 创建TCP连接
func NewTCPConnection(conn net.Conn, config *Config) *TCPConnection {
	return &TCPConnection{
		id:     uuid.New().String(),
		conn:   conn,
		config: config,
	}
}

// ID 获取连接ID
func (c *TCPConnection) ID() string {
	return c.id
}

// RemoteAddr 获取远程地址
func (c *TCPConnection) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

// Send 发送数据
func (c *TCPConnection) Send(data []byte) error {
	if c.isClosed.Load() {
		return fmt.Errorf("connection closed")
	}

	if err := c.conn.SetWriteDeadline(time.Now().Add(c.config.WriteTimeout)); err != nil {
		return err
	}

	_, err := c.conn.Write(data)
	return err
}

// Close 关闭连接
func (c *TCPConnection) Close() error {
	if c.isClosed.Swap(true) {
		return nil // 已经关闭
	}
	return c.conn.Close()
}

// SetReadDeadline 设置读取超时
func (c *TCPConnection) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

// SetWriteDeadline 设置写入超时
func (c *TCPConnection) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}

// IsClosed 检查连接是否已关闭
func (c *TCPConnection) IsClosed() bool {
	return c.isClosed.Load()
}