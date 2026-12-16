# rrbench

A load generator for [redis-rs](https://github.com/Numeez/redis-rs), built on the `rrclient` package. It opens many concurrent connections, sends a single command type as fast as the server answers, and reports throughput and latency percentiles.

## Build

```bash
go build -o rrbench ./cmd/rrbench
```

Build the binary rather than using `go run`, so compilation doesn't compete with the measurement.

## Usage

```bash
./rrbench -cmd get -conns 100 -keys 10000 -size 16 -duration 30s -warmup 5s
```

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:6969` | Server address |
| `-cmd` | `ping` | Command to benchmark: `ping`, `get` or `set` |
| `-conns` | `10` | Number of concurrent connections, one goroutine and one client each |
| `-keys` | `1000` | Number of distinct keys (`key:0` … `key:N-1`), used by `get` and `set` |
| `-size` | `16` | Value size in bytes, used by `get` and `set` |
| `-warmup` | `5s` | Load is sent but not measured for this long |
| `-duration` | `30s` | Measurement period after the warm-up |

## Output

```
cmd=get conns=100 size=16B keys=1000 warmup=2s duration=10s
requests:  1799065 successful, 0 errors
ops/sec:   179906
latency:   p50=516.875µs p90=752.5µs p99=1.0725ms p99.9=1.3735ms max=2.597959ms
```

- **ops/sec**: successful requests per second during the measurement period.
- **p50 / p90 / p99 / p99.9**: the latency below which 50%, 90%, 99% and 99.9% of requests completed. The gap between p50 and p99.9 shows how consistent the server is.
- **max**: the single slowest request. Often caused by the operating system rather than the server, so don't read too much into one value.
- **errors**: failed requests, including a `get` that finds no key. Should be 0; anything else means the results are not trustworthy.

## How it measures

- **One client per connection.** Each goroutine owns its own `rrclient.Client`, so the client's internal lock never serialises the workers.
- **Closed loop.** Each connection sends a request, waits for the response, then sends the next. This finds maximum throughput, but see the limitations below.
- **Warm-up excluded.** Requests that start before the warm-up ends are sent but not recorded, so connection setup, first allocations and cold caches don't distort the results.
- **Prefill.** For `get` and `set`, every key from `key:0` to `key:N-1` is written once before the run starts, so every `get` finds its key and every `set` overwrites an existing one.
- **Timing covers only the request.** Key selection happens before the timer starts.
- **No shared state while measuring.** Each worker records into its own slice; results are merged and sorted at the end.

## Running a fair benchmark

1. Build redis-rs in release mode: `cargo build --release`. Debug builds are many times slower.
2. **Restart the server before every run.** It keeps data until it stops, so keys from a previous run with different `-keys` or `-size` would change the result.
3. Change one flag at a time.
4. Run each test at least three times and compare.
5. Watch CPU during the run: `top -o cpu -stats pid,command,cpu,th`. If redis-rs is not close to 100% (one core), the server is not the bottleneck, and the result reflects the client or the machine.

## Results

Setup: MacBook Air (Apple Silicon), redis-rs release build, client and server on the same machine over localhost, `-warmup 2s -duration 10s`.

### Effect of connection count (`ping`)

| Connections | ops/sec | p50 | p99 | p99.9 | max |
|---|---|---|---|---|---|
| 1 | 46,050 | 21.5 µs | 37.8 µs | 55.8 µs | 154.7 µs |
| 100 | 180,438 | 522 µs | 1.06 ms | 1.43 ms | 1.85 ms |
| 500 | 176,544 | 2.66 ms | 3.92 ms | 4.59 ms | 7.23 ms |

- With one connection, throughput is bounded by round-trip time: 1 / 21.7 µs ≈ 46,000 ops/sec.
- From 100 connections on, throughput stops increasing and latency grows in proportion to the number of connections (Little's Law: 500 / 176,544 ≈ 2.8 ms). Extra connections only queue.
- Tail latency stays within about 3× of p50 at every load: no stalls.

### Effect of keyspace size (`get`, 100 connections, 16-byte values)

| Keys | ops/sec | p50 | p99 | p99.9 | max |
|---|---|---|---|---|---|
| 1,000 | 179,906 | 517 µs | 1.07 ms | 1.37 ms | 2.60 ms |
| 1,000,000 | 157,275 | 587 µs | 1.20 ms | 1.64 ms | 4.38 ms |

- A `get` on a small keyspace costs the same as a `ping`: the lookup is negligible next to the round trip.
- At one million keys, throughput drops about 13% (about 0.8 µs more per request), consistent with several cache misses per lookup from pointer chasing through the chained hash table.

### Where the server's time goes

Profiling redis-rs with `samply` under 500 connections showed:

| Function | Share of samples |
|---|---|
| `poll` (system call) | ~32% |
| `Client::try_write` (the `write` system call) | ~31% |

The server is system-call-bound: `poll` rescans every connection on each loop iteration, and every response costs one `write`. During these runs redis-rs stayed at 80–90% CPU while rrbench used about 330%, so the load generator also limits the measured maximum.

### Reference: real Redis on the same machine

`redis-benchmark -t ping,get -c 100 -n 2000000 -q`: about 189,000 requests/sec for both `PING` and `GET`, p50 0.279 ms.

This is not a like-for-like comparison: the client, the protocol and the client's own overhead all differ, and both results appear to be limited by the round trip rather than by either server.

## Limitations

- **Coordinated omission.** In a closed loop, a slow response also delays the next request, so stalls are under-represented in the tail percentiles. A fixed-rate (open-loop) mode would measure tail latency more honestly.
- **No pipelining.** Each connection has one request in flight, which keeps the benchmark round-trip-bound.
- **Client and server share the machine.** They compete for CPU; for the server's true maximum, run them on separate machines.
- **One command per run.** A mixed read/write workload is not implemented yet.

## Next steps

- Add `-pipeline N` to send N requests per round trip and test the system-call hypothesis directly.
- Add an open-loop `-rate` mode for accurate tail latency.
- Add a `mixed` command with a configurable read/write ratio.
- Re-run after switching redis-rs from `poll` to `kqueue`/`epoll`, and compare.