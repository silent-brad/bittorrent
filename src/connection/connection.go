package connection

import (
	"net"
	"time"
)

type Connection struct {
	Address string
	Conn    net.Conn
}

func TCP(address string, timeout int) (*Connection, error) {
	c, err := net.DialTimeout("tcp", address, time.Duration(timeout)*time.Second)
	return &Connection{address, c}, err
}

func (c *Connection) Send(data []byte) error {
	_, err := c.Conn.Write(data)
	return err
}

func (c *Connection) Receive(size int) ([]byte, error) {
	buf := make([]byte, size)
	_, err := c.Conn.Read(buf)
	return buf, err
}
