package readcache

import (
	"context"
	"errors"
	"github.com/redis/go-redis/v9"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type memory struct {
	mu      sync.Mutex
	entries map[string]string
	fail    bool
}

func (m *memory) Get(ctx context.Context, k string) *redis.StringCmd {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return redis.NewStringResult("", errors.New("offline"))
	}
	v, ok := m.entries[k]
	if !ok {
		return redis.NewStringResult("", redis.Nil)
	}
	return redis.NewStringResult(v, nil)
}
func (m *memory) Set(ctx context.Context, k string, v interface{}, ttl time.Duration) *redis.StatusCmd {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return redis.NewStatusResult("", errors.New("offline"))
	}
	m.entries[k] = string(v.([]byte))
	return redis.NewStatusResult("OK", nil)
}
func TestReadCacheCoalescesAndSeparatesActorsRevisions(t *testing.T) {
	b := &memory{entries: map[string]string{}}
	a := &Cache{Backend: b}
	otherReplica := &Cache{Backend: b}
	var loads atomic.Int32
	loader := func(context.Context) ([]byte, error) {
		loads.Add(1)
		time.Sleep(10 * time.Millisecond)
		return []byte(`{"total":1}`), nil
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := a.Load(context.Background(), "provider:1:rev:1", time.Second, loader); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if loads.Load() != 1 {
		t.Fatal("stampede", loads.Load())
	}
	otherReplica.Load(context.Background(), "provider:1:rev:1", time.Second, loader)
	if loads.Load() != 1 {
		t.Fatal("not shared")
	}
	a.Load(context.Background(), "provider:2:rev:1", time.Second, loader)
	a.Load(context.Background(), "provider:1:rev:2", time.Second, loader)
	if loads.Load() != 3 {
		t.Fatal("keys crossed")
	}
}
func TestCacheFailureFallsBackAndErrorsAreNotStored(t *testing.T) {
	b := &memory{entries: map[string]string{}, fail: true}
	c := &Cache{Backend: b}
	v, e := c.Load(context.Background(), "key", time.Second, func(context.Context) ([]byte, error) { return []byte("fresh"), nil })
	if e != nil || string(v) != "fresh" {
		t.Fatal(e)
	}
	b.fail = false
	c.Load(context.Background(), "bad", time.Second, func(context.Context) ([]byte, error) { return nil, errors.New("db") })
	if len(b.entries) != 0 {
		t.Fatal("error cached")
	}
}
