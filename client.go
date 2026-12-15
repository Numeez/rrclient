package main

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"
)

type Client struct {
	address string
	timeout time.Duration
	conn    net.Conn
	mu      sync.Mutex
}

func Dial(addr string, timeout time.Duration) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	return &Client{
		conn:    conn,
		timeout: timeout,
		address: addr,
	}, nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil
	}
	err := c.Close()
	c.conn = nil
	return err

}

func (c *Client) connect() error {
	connection, err := net.DialTimeout("tcp", c.address, c.timeout)
	if err != nil {
		return err
	}
	c.conn = connection
	return nil
}

func (c *Client) Do(ctx context.Context, args ...string) (Value, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		if err := c.connect(); err != nil {
			return Value{}, err
		}
	}

	deadline, ok := ctx.Deadline()
	if !ok {
		if err := c.conn.SetDeadline(time.Now().Add(c.timeout)); err != nil {
			return Value{}, err
		}
	} else {
		if err := c.conn.SetDeadline(deadline); err != nil {
			return Value{}, err
		}
	}
	request := encodeRequest(args)
	_, err := c.conn.Write(request)
	if err != nil {
		c.conn.Close()
		c.conn = nil
		return Value{}, err
	}
	value, err := decodeResponse(c.conn)
	if err != nil {
		var se *ServerError
		if !errors.As(err, &se) {
			c.conn.Close()
			c.conn = nil

		}
		return Value{}, err
	}
	return value, nil
}
