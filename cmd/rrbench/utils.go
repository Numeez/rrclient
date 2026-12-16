package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/Numeez/rrclient"
)

type config struct {
	address     string
	connections int
	size        int
	duration    time.Duration
	keys        int
	warmup      time.Duration
	cmd         string
}

type result struct {
	latencies []time.Duration
	errors    int
}

func (c config) validate() error {
	if c.address == "" {
		return errors.New("-addr must not be empty")
	}
	if c.connections < 1 {
		return fmt.Errorf("-conns must be at least 1, got %d", c.connections)
	}
	if c.keys < 1 {
		return fmt.Errorf("-keys must be at least 1, got %d", c.keys)
	}
	if c.size < 0 {
		return fmt.Errorf("-size must not be negative, got %d", c.size)
	}
	if c.duration <= 0 {
		return fmt.Errorf("-duration must be positive, got %v", c.duration)
	}
	if c.warmup < 0 {
		return fmt.Errorf("-warmup must not be negative, got %v", c.warmup)
	}
	switch c.cmd {
	case "ping", "set", "get":
	default:
		return fmt.Errorf("-cmd must be one of ping, set, get, got %q", c.cmd)
	}
	return nil
}

func InitConfig() config {
	var cfg config
	flag.StringVar(&cfg.address, "addr", "127.0.0.1:6969", "server address")
	flag.IntVar(&cfg.connections, "conns", 10, "number of concurrent connections")
	flag.IntVar(&cfg.keys, "keys", 1000, "number of keys")
	flag.IntVar(&cfg.size, "size", 16, "size of value in bytes")
	flag.StringVar(&cfg.cmd, "cmd", "ping", "command to benchmark: ping, set, get, mixed")
	flag.DurationVar(&cfg.duration, "duration", 30*time.Second, "measurement duration")
	flag.DurationVar(&cfg.warmup, "warmup", 5*time.Second, "warmup time")
	flag.Parse()
	cfg.cmd = strings.ToLower(cfg.cmd)
	return cfg

}

func prefill(cfg config) error {
	switch cfg.cmd {
	case "get", "set":
		client, err := rrclient.Dial(cfg.address, time.Second*5)
		if err != nil {
			return err
		}
		defer client.Close()
		value := strings.Repeat("x", cfg.size)
		for i := range cfg.keys {
			key := keyName(i)
			if err := client.Set(context.Background(), key, value); err != nil {
				return err
			}
		}
	}

	return nil
}

func keyName(i int) string {
	return fmt.Sprintf("key:%d", i)
}
