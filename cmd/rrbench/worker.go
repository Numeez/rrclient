package main

import (
	"context"
	"sync"
	"time"

	"github.com/Numeez/rrclient"
)

func worker(wg *sync.WaitGroup, address string, measureFrom, stopAt time.Time, slot *result) {
	defer wg.Done()
	result := result{}
	client, err := rrclient.Dial(address, time.Second*5)
	if err != nil {
		slot.errors++
		return
	}
	defer client.Close()
	for time.Now().Before(stopAt) {
		t0 := time.Now()
		err := client.Ping(context.Background())
		elapsed := time.Since(t0)
		if t0.After(measureFrom) {
			if err != nil {
				result.errors += 1
				continue
			}
			result.latencies = append(result.latencies, elapsed)

		}
	}
	*slot = result

}
