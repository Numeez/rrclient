package rrclient

import (
	"context"
	"errors"
	"fmt"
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
	err := c.conn.Close()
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

func (c *Client) Ping(ctx context.Context) error {
	value, err := c.Do(ctx, "ping")
	if err != nil {
		return err
	}
	if value.Kind != KindStr {
		return unexpectedKind("ping", value.Kind)
	}
	return nil
}
func (c *Client) Set(ctx context.Context, key, value string) error {
	data, err := c.Do(ctx, "set", key, value)
	if err != nil {
		return err
	}
	if data.Kind != KindNil {
		return unexpectedKind("set", data.Kind)
	}
	return nil
}
func (c *Client) Get(ctx context.Context, key string) ([]byte, bool, error) {
	value, err := c.Do(ctx, "get", key)
	if err != nil {
		return nil, false, err
	}
	if value.Kind == KindNil {
		return nil, false, nil
	}
	if value.Kind != KindStr {
		err := unexpectedKind("get", value.Kind)
		return nil, false, err
	}

	return value.Str, true, nil
}
func (c *Client) Delete(ctx context.Context, key string) (bool, error) {
	value, err := c.Do(ctx, "del", key)
	if err != nil {
		return false, err
	}
	if value.Kind != KindInt {
		return false, unexpectedKind("del", value.Kind)
	}
	switch value.Int {
	case 1:
		return true, nil
	case 0:
		return false, nil
	default:
		return false, fmt.Errorf("del: unexpected integer %d", value.Int)
	}
}

func (c *Client) Keys(ctx context.Context) ([]string, error) {
	value, err := c.Do(ctx, "keys")
	if err != nil {
		return nil, err
	}

	if value.Kind != KindArr {
		return nil, unexpectedKind("keys", value.Kind)
	}
	result := make([]string, 0, len(value.Arr))
	for _, val := range value.Arr {
		if val.Kind != KindStr {
			return nil, unexpectedKind("keys", val.Kind)
		}
		result = append(result, string(val.Str))
	}
	return result, nil
}
func unexpectedKind(cmd string, kind Kind) error {
	return fmt.Errorf("invalid response for command %s received kind: %v", cmd, kind)
}
