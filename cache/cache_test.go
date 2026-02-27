package cache

import (
	"bytes"
	"net/http"
	"testing"
	"time"
)

type cacheConfig struct {
	ttl         time.Duration
	sizeLimit   uint64
	memoryLimit uint64
}

func newTestCache(cfg cacheConfig) *Cache {
	var sizePtr *uint64
	var memPtr *uint64

	if cfg.sizeLimit != 0 {
		sizePtr = &cfg.sizeLimit
	}
	if cfg.memoryLimit != 0 {
		memPtr = &cfg.memoryLimit
	}

	return NewCache(cfg.ttl, sizePtr, memPtr)
}

func makeCacheable(body []byte) CacheableObject {
	return CacheableObject{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       body,
	}
}

func TestCache_SetAndGet(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   10,
		memoryLimit: 256,
	})

	expected := []byte("value1")
	c.Set("key1", makeCacheable(expected), nil)

	val, ok := c.Get("key1")
	if !ok {
		t.Fatal("Expected key1 to exist")
	}

	if !bytes.Equal(val.Body, expected) {
		t.Fatalf("Expected %s, got %s", expected, val.Body)
	}
}

func TestCache_Expiration(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         50 * time.Millisecond,
		sizeLimit:   10,
		memoryLimit: 256,
	})

	c.Set("key1", makeCacheable([]byte("value1")), nil)
	time.Sleep(100 * time.Millisecond)

	if _, ok := c.Get("key1"); ok {
		t.Fatal("Expected key1 to have expired")
	}
}

func TestCache_CustomTTL(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   10,
		memoryLimit: 256,
	})

	ttl := 100 * time.Millisecond
	c.Set("key1", makeCacheable([]byte("value1")), &ttl)
	time.Sleep(50 * time.Millisecond)

	if _, ok := c.Get("key1"); !ok {
		t.Fatal("Expected key1 to still exist")
	}

	time.Sleep(60 * time.Millisecond)
	if _, ok := c.Get("key1"); ok {
		t.Fatal("Expected key1 to have expired")
	}
}

func TestCache_Delete(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   10,
		memoryLimit: 256,
	})

	c.Set("key1", makeCacheable([]byte("value1")), nil)
	c.Delete("key1")

	if _, ok := c.Get("key1"); ok {
		t.Fatal("Expected key1 to be deleted")
	}
}

func TestCache_Clear(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   10,
		memoryLimit: 256,
	})

	c.Set("key1", makeCacheable([]byte("value1")), nil)
	c.Set("key2", makeCacheable([]byte("value2")), nil)
	c.Clear()

	if _, ok := c.Get("key1"); ok {
		t.Fatal("Expected key1 to be cleared")
	}
	if _, ok := c.Get("key2"); ok {
		t.Fatal("Expected key2 to be cleared")
	}
}

func TestCache_SizeLimit(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   2,
		memoryLimit: 256,
	})

	expected := []byte("value3")
	c.Set("key1", makeCacheable([]byte("value1")), nil)
	c.Set("key2", makeCacheable([]byte("value2")), nil)
	c.Set("key3", makeCacheable(expected), nil)

	if _, ok := c.Get("key1"); ok {
		t.Fatal("Expected key1 to be cleared due to size limit")
	}
	if _, ok := c.Get("key2"); ok {
		t.Fatal("Expected key2 to be cleared due to size limit")
	}

	val, ok := c.Get("key3")
	if !ok {
		t.Fatal("Expected key3 to exist after clearing the cache")
	}
	if !bytes.Equal(val.Body, expected) {
		t.Fatalf("Expected %s, got %s", expected, val.Body)
	}
}

func TestCache_InvalidTypeHandling(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   10,
		memoryLimit: 256,
	})

	c.store.Store("key1", "not a cacheEntry")

	val, ok := c.Get("key1")
	if ok || val != nil {
		t.Fatal("Expected invalid type entry to be deleted and return nil")
	}
}

func TestCache_MemoryLimitExceededClearsCache(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   10,
		memoryLimit: 10,
	})

	c.Set("key1", makeCacheable([]byte("12345")), nil) // 5 bytes
	c.Set("key2", makeCacheable([]byte("abcde")), nil) // 5 bytes
	c.Set("key3", makeCacheable([]byte("zzzzz")), nil) // triggers clear

	if _, ok := c.Get("key1"); ok {
		t.Fatal("Expected key1 to be cleared due to memory limit")
	}
	if _, ok := c.Get("key2"); ok {
		t.Fatal("Expected key2 to be cleared due to memory limit")
	}

	val, ok := c.Get("key3")
	if !ok || !bytes.Equal(val.Body, []byte("zzzzz")) {
		t.Fatal("Expected key3 to exist with correct value")
	}
}

func TestCache_MemoryLimitSingleLargeEntry(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   4,
		memoryLimit: 3,
	})

	largeValue := []byte("12345")
	c.Set("key1", makeCacheable(largeValue), nil)

	val, ok := c.Get("key1")
	if !ok || !bytes.Equal(val.Body, largeValue) {
		t.Fatal("Expected key1 to exist even if it exceeds memory limit alone")
	}
}

func TestCache_MemoryUsageAfterDelete(t *testing.T) {
	c := newTestCache(cacheConfig{
		ttl:         5 * time.Second,
		sizeLimit:   10,
		memoryLimit: 256,
	})

	c.Set("key1", makeCacheable([]byte("12345")), nil)
	c.Set("key2", makeCacheable([]byte("abcde")), nil)

	c.Delete("key1")
	c.Set("key3", makeCacheable([]byte("zzzzz")), nil)

	if _, ok := c.Get("key2"); !ok {
		t.Fatal("Expected key2 to still exist after delete freed memory")
	}
	if _, ok := c.Get("key3"); !ok {
		t.Fatal("Expected key3 to exist after delete freed memory")
	}
}
