package main

import (
	"context"
	"log"
	"time"
)

func main() {
	client, err := Dial("127.0.0.1:6969", time.Second*10)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	value, err := client.Do(ctx, "ping")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("%+v\n", string(value.Str))

}
