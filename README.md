# rrclient

A Go client for [redis-rs](https://github.com/Numeez/redis-rs), a Redis-like in-memory key-value server written in Rust.

redis-rs uses its own length-prefixed binary protocol rather than RESP, so standard Redis clients can't talk to it. This package implements that protocol with no dependencies beyond the Go standard library.

## Features

- **Typed helpers** for common commands: `Ping`, `Set`, `Get`, `Delete`, `Keys`
- **`Do`** for sending any command and getting the raw decoded response
- **Safe for concurrent use:** one connection shared across goroutines, with each request and response kept together
- **Automatic reconnection:** after a connection error (or the server closing an idle connection), the next call dials again
- **Deadlines** taken from the `context.Context`, with a default when none is set
- **Hardened decoder:** rejects truncated data, unknown tags, oversized lengths (over 32 MB) and arrays nested more than 32 levels deep, instead of panicking or allocating unbounded memory
- **Server errors are typed:** a rejected command returns a `*ServerError`, separate from network errors

## Install

```bash
go get github.com/Numeez/rrclient
```

Requires Go 1.22 or later.

## Usage

```go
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
```

## API

| Method | Returns | Notes |
|---|---|---|
| `Dial(addr, timeout)` | `*Client, error` | `timeout` is used for dialling and as the default request deadline |
| `Ping(ctx)` | `error` | |
| `Set(ctx, key, value)` | `error` | Clears any TTL on the key |
| `Get(ctx, key)` | `[]byte, bool, error` | `false` means the key doesn't exist; an empty value returns `true` |
| `Delete(ctx, key)` | `bool, error` | `true` if a key was deleted |
| `Keys(ctx)` | `[]string, error` | |
| `Do(ctx, args...)` | `Value, error` | Any command, e.g. `Do(ctx, "zscore", "board", "alice")` |
| `Close()` | `error` | Safe to call more than once |

`Value` has a `Kind` (`KindNil`, `KindStr`, `KindInt`, `KindDbl`, `KindArr`) and one field filled in to match it: `Str`, `Int`, `Dbl` or `Arr`.

### Errors

- **`*ServerError`** (check with `errors.As`): the server received the command and rejected it, for example a wrong type or bad arguments. The connection is still usable.
- **Any other error**: a network or protocol problem. The connection is closed, and the next call reconnects.

Failed requests are **not retried automatically**, because a write may have reached the server before the connection broke. The caller decides whether to retry.

## Protocol

All integers are little-endian.

**Request:** `u32 total_len`, `u32 nstr`, then `nstr` strings, each a `u32` length followed by the bytes.

**Response:** `u32 total_len`, then one tagged value:

| Tag | Type | Payload |
|---|---|---|
| 0 | nil | none |
| 1 | error | `u32` code, `u32` length, message |
| 2 | string | `u32` length, bytes |
| 3 | integer | `i64` |
| 4 | double | `f64` |
| 5 | array | `u32` count, then that many tagged values |

## Command-line tool

`cmd/rrcli` is a small example program built on this package:

```bash
go run ./cmd/rrcli
```

## Testing

```bash
go test -race ./...
```

Unit tests cover the encoder and decoder, including malformed and hostile input. Integration tests run against a real redis-rs server and are skipped unless `RRCLIENT_ADDR` is set:

```bash
# in the redis-rs repository
cargo run --release

# in this repository
RRCLIENT_ADDR=127.0.0.1:6969 go test -race -v ./...
```

Add `-short` to skip the slow test that waits for the server's idle timeout.

## Limitations

- Each `Client` uses a single connection, so concurrent requests on one client run one at a time. Use several clients for parallel throughput.
- Context cancellation is honoured through deadlines only: a context that is cancelled without a deadline doesn't interrupt a request already in progress.