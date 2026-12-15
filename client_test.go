package rrclient

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"
)

func testAddr(t *testing.T) string {
	t.Helper()
	addr := os.Getenv("RRCLIENT_ADDR")
	if addr == "" {
		t.Skip("set RRCLIENT_ADDR (e.g. 127.0.0.1:6969) to run integration tests")
	}
	return addr
}

func newTestClient(t *testing.T) *Client {
	t.Helper()
	c, err := Dial(testAddr(t), 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func testKey(t *testing.T, name string) string {
	return fmt.Sprintf("rrclient-test:%s:%d:%s", t.Name(), time.Now().UnixNano(), name)
}

func mustDo(t *testing.T, c *Client, args ...string) Value {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	v, err := c.Do(ctx, args...)
	if err != nil {
		t.Fatalf("%v: unexpected error: %v", args, err)
	}
	return v
}

func expectServerError(t *testing.T, c *Client, args ...string) *ServerError {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := c.Do(ctx, args...)
	var se *ServerError
	if !errors.As(err, &se) {
		t.Fatalf("%v: expected *ServerError, got %v", args, err)
	}
	return se
}

func TestIntegrationPing(t *testing.T) {
	c := newTestClient(t)
	v := mustDo(t, c, "ping")
	if v.Kind != KindStr || len(v.Str) == 0 {
		t.Errorf("ping: got %+v, want a non-empty string", v)
	}
}

func TestIntegrationStrings(t *testing.T) {
	c := newTestClient(t)
	key := testKey(t, "k")
	t.Cleanup(func() { mustDo(t, c, "del", key) })

	tests := []struct {
		name  string
		value string
	}{
		{name: "simple", value: "numeez"},
		{name: "empty", value: ""},
		{name: "spaces", value: "hello world"},
		{name: "utf-8", value: "नमस्ते é"},
		{name: "binary", value: "\x00\x01\xff\n"},
		{name: "large", value: string(make([]byte, 1<<20))},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if v := mustDo(t, c, "set", key, tc.value); v.Kind != KindNil {
				t.Fatalf("set: got %+v, want nil", v)
			}
			v := mustDo(t, c, "get", key)
			if v.Kind != KindStr {
				t.Fatalf("get: got kind %d, want KindStr", v.Kind)
			}
			if string(v.Str) != tc.value {
				t.Errorf("get: got %d bytes, want %d bytes", len(v.Str), len(tc.value))
			}
		})
	}
}

func TestIntegrationMissingKey(t *testing.T) {
	c := newTestClient(t)
	key := testKey(t, "missing")

	if v := mustDo(t, c, "get", key); v.Kind != KindNil {
		t.Errorf("get missing: got %+v, want nil", v)
	}
	if v := mustDo(t, c, "del", key); v.Kind != KindInt || v.Int != 0 {
		t.Errorf("del missing: got %+v, want int 0", v)
	}
	if v := mustDo(t, c, "pttl", key); v.Kind != KindInt || v.Int != -2 {
		t.Errorf("pttl missing: got %+v, want int -2", v)
	}
}

func TestIntegrationDel(t *testing.T) {
	c := newTestClient(t)
	key := testKey(t, "k")

	mustDo(t, c, "set", key, "v")
	if v := mustDo(t, c, "del", key); v.Kind != KindInt || v.Int != 1 {
		t.Errorf("first del: got %+v, want int 1", v)
	}
	if v := mustDo(t, c, "del", key); v.Kind != KindInt || v.Int != 0 {
		t.Errorf("second del: got %+v, want int 0", v)
	}
	if v := mustDo(t, c, "get", key); v.Kind != KindNil {
		t.Errorf("get after del: got %+v, want nil", v)
	}
}

func TestIntegrationKeys(t *testing.T) {
	c := newTestClient(t)
	want := []string{testKey(t, "a"), testKey(t, "b"), testKey(t, "c")}
	for _, k := range want {
		mustDo(t, c, "set", k, "v")
	}
	t.Cleanup(func() {
		for _, k := range want {
			mustDo(t, c, "del", k)
		}
	})

	v := mustDo(t, c, "keys")
	if v.Kind != KindArr {
		t.Fatalf("keys: got kind %d, want KindArr", v.Kind)
	}
	found := map[string]bool{}
	for _, e := range v.Arr {
		if e.Kind != KindStr {
			t.Fatalf("keys element: got kind %d, want KindStr", e.Kind)
		}
		found[string(e.Str)] = true
	}
	for _, k := range want {
		if !found[k] {
			t.Errorf("keys: missing %q", k)
		}
	}
}

func TestIntegrationTTL(t *testing.T) {
	c := newTestClient(t)
	key := testKey(t, "k")
	t.Cleanup(func() { mustDo(t, c, "del", key) })

	mustDo(t, c, "set", key, "v")
	if v := mustDo(t, c, "pttl", key); v.Kind != KindInt || v.Int != -1 {
		t.Errorf("pttl without ttl: got %+v, want int -1", v)
	}
	if v := mustDo(t, c, "pexpire", key, "60000"); v.Kind != KindInt || v.Int != 1 {
		t.Errorf("pexpire: got %+v, want int 1", v)
	}
	v := mustDo(t, c, "pttl", key)
	if v.Kind != KindInt || v.Int <= 0 || v.Int > 60000 {
		t.Errorf("pttl: got %+v, want 0 < ttl <= 60000", v)
	}

	mustDo(t, c, "pexpire", key, "200")
	time.Sleep(500 * time.Millisecond)
	if v := mustDo(t, c, "get", key); v.Kind != KindNil {
		t.Errorf("get after expiry: got %+v, want nil", v)
	}
}

func TestIntegrationSortedSet(t *testing.T) {
	c := newTestClient(t)
	key := testKey(t, "z")
	t.Cleanup(func() { mustDo(t, c, "del", key) })

	if v := mustDo(t, c, "zadd", key, "20", "bob"); v.Kind != KindInt || v.Int != 1 {
		t.Errorf("zadd new: got %+v, want int 1", v)
	}
	if v := mustDo(t, c, "zadd", key, "10", "alice"); v.Kind != KindInt || v.Int != 1 {
		t.Errorf("zadd new: got %+v, want int 1", v)
	}
	if v := mustDo(t, c, "zadd", key, "10", "alice"); v.Kind != KindInt || v.Int != 0 {
		t.Errorf("zadd existing: got %+v, want int 0", v)
	}
	if v := mustDo(t, c, "zscore", key, "bob"); v.Kind != KindDbl || v.Dbl != 20 {
		t.Errorf("zscore: got %+v, want double 20", v)
	}
	if v := mustDo(t, c, "zscore", key, "nobody"); v.Kind != KindNil {
		t.Errorf("zscore missing member: got %+v, want nil", v)
	}

	got := mustDo(t, c, "zquery", key, "0", "", "0", "10")
	want := Value{Kind: KindArr, Arr: []Value{
		{Kind: KindStr, Str: []byte("alice")},
		{Kind: KindDbl, Dbl: 10},
		{Kind: KindStr, Str: []byte("bob")},
		{Kind: KindDbl, Dbl: 20},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("zquery:\n got %+v\nwant %+v", got, want)
	}

	if v := mustDo(t, c, "zrem", key, "alice"); v.Kind != KindInt || v.Int != 1 {
		t.Errorf("zrem: got %+v, want int 1", v)
	}
	got = mustDo(t, c, "zquery", key, "0", "", "0", "10")
	if got.Kind != KindArr || len(got.Arr) != 2 {
		t.Errorf("zquery after zrem: got %+v, want 2 elements", got)
	}
}

func TestIntegrationServerErrorKeepsConnection(t *testing.T) {
	c := newTestClient(t)
	str := testKey(t, "s")
	zset := testKey(t, "z")
	t.Cleanup(func() {
		mustDo(t, c, "del", str)
		mustDo(t, c, "del", zset)
	})
	mustDo(t, c, "set", str, "v")
	mustDo(t, c, "zadd", zset, "1", "m")

	tests := []struct {
		name string
		args []string
	}{
		{name: "zadd on string", args: []string{"zadd", str, "1", "x"}},
		{name: "get on zset", args: []string{"get", zset}},
		{name: "unknown command", args: []string{"nosuchcommand"}},
		{name: "wrong arg count", args: []string{"get"}},
		{name: "bad score", args: []string{"zadd", zset, "notanumber", "x"}},
		{name: "negative ttl", args: []string{"pexpire", str, "-100"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			se := expectServerError(t, c, tc.args...)
			if se.Msg == "" {
				t.Errorf("server error has an empty message")
			}
			if v := mustDo(t, c, "ping"); v.Kind != KindStr {
				t.Errorf("ping after server error: got %+v", v)
			}
		})
	}
}

func TestIntegrationConcurrentDo(t *testing.T) {
	c := newTestClient(t)
	const workers = 8
	const perWorker = 50

	var wg sync.WaitGroup
	errs := make(chan error, workers*perWorker)
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range perWorker {
				key := fmt.Sprintf("%s:%d:%d", testKey(t, "c"), w, i)
				value := fmt.Sprintf("value-%d-%d", w, i)
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				if _, err := c.Do(ctx, "set", key, value); err != nil {
					errs <- fmt.Errorf("set %s: %w", key, err)
					cancel()
					return
				}
				v, err := c.Do(ctx, "get", key)
				if err != nil {
					errs <- fmt.Errorf("get %s: %w", key, err)
				} else if string(v.Str) != value {
					errs <- fmt.Errorf("get %s: got %q, want %q", key, v.Str, value)
				}
				c.Do(ctx, "del", key)
				cancel()
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestIntegrationManyClients(t *testing.T) {
	addr := testAddr(t)
	const clients = 20

	var wg sync.WaitGroup
	errs := make(chan error, clients)
	for i := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := Dial(addr, 2*time.Second)
			if err != nil {
				errs <- err
				return
			}
			defer c.Close()
			key := fmt.Sprintf("%s:%d", testKey(t, "m"), i)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := c.Do(ctx, "set", key, key); err != nil {
				errs <- err
				return
			}
			v, err := c.Do(ctx, "get", key)
			if err != nil {
				errs <- err
				return
			}
			if string(v.Str) != key {
				errs <- fmt.Errorf("client %d: got %q, want %q", i, v.Str, key)
			}
			c.Do(ctx, "del", key)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestIntegrationExpiredContext(t *testing.T) {
	c := newTestClient(t)
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	_, err := c.Do(ctx, "ping")
	if err == nil {
		t.Fatal("expected an error with an expired deadline, got nil")
	}
	var se *ServerError
	if errors.As(err, &se) {
		t.Fatalf("expected an I/O error, got server error %v", se)
	}
	if v := mustDo(t, c, "ping"); v.Kind != KindStr {
		t.Errorf("ping after reconnect: got %+v", v)
	}
}

func TestIntegrationReconnectAfterIdleTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: waits for the server's idle timeout")
	}
	c := newTestClient(t)
	mustDo(t, c, "ping")

	time.Sleep(6 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := c.Do(ctx, "ping"); err == nil {
		t.Fatal("expected an error after the server closed the idle connection, got nil")
	}
	if v := mustDo(t, c, "ping"); v.Kind != KindStr {
		t.Errorf("ping after reconnect: got %+v", v)
	}
}

func TestIntegrationCloseIsIdempotent(t *testing.T) {
	c := newTestClient(t)
	if err := c.Close(); err != nil {
		t.Fatalf("first close: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
	if v := mustDo(t, c, "ping"); v.Kind != KindStr {
		t.Errorf("ping after close reconnects: got %+v", v)
	}
}

func TestIntegrationDialFailure(t *testing.T) {
	testAddr(t)
	_, err := Dial("127.0.0.1:1", 500*time.Millisecond)
	if err == nil {
		t.Fatal("expected dial to an unused port to fail")
	}
}
