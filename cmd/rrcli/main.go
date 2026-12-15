package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Numeez/rrclient"
)

func main() {
	client, err := rrclient.Dial("127.0.0.1:6969", 2*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	if err := client.Set(ctx, "name", "numeez"); err != nil {
		log.Fatal(err)
	}

	value, found, err := client.Get(ctx, "name")
	if err != nil {
		log.Fatal(err)
	}
	if found {
		fmt.Println("name =", string(value))
	}

	deleted, err := client.Delete(ctx, "name")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("deleted:", deleted)

	_, err = client.Do(ctx, "zadd", "board", "10", "alice")
	var se *rrclient.ServerError
	if errors.As(err, &se) {
		fmt.Println("server rejected the command:", se.Msg)
	}
}
