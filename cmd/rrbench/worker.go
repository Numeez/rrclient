package main

import (
	"context"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/Numeez/rrclient"
)

func worker(ctx context.Context, wg *sync.WaitGroup, cfg config, measureFrom, stopAt time.Time, slot *result) {
	defer wg.Done()
	result := result{}
	client, err := rrclient.Dial(cfg.address, time.Second*5)
	if err != nil {
		slot.errors++
		return
	}
	defer client.Close()
	value := strings.Repeat("x", cfg.size)
	for time.Now().Before(stopAt) {
		key := keyName(rand.Intn(cfg.keys))

		t0 := time.Now()
		var err error
		switch cfg.cmd {
		case "ping":
			err = client.Ping(ctx)
		case "get":
			_, _, err = client.Get(ctx, key)
		case "set":
			err = client.Set(ctx, key, value)
		}
		elapsed := time.Since(t0)

		if t0.Before(measureFrom) {
			continue
		}
		if err != nil {
			result.errors++
			continue
		}
		result.latencies = append(result.latencies, elapsed)
	}
	*slot = result

}
