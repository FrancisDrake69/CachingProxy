package cache

import (
	"math"
	"net/http"
	"sync"
	"time"
)

type cacheEntry struct {
	*CacheableObject
	expiry time.Time
}

type CacheableObject struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

type Cache struct {
	store             sync.Map
	defaultTTL        time.Duration
	currentSize       uint64
	sizeLimit         uint64
	currentMemoryUsed uint64
	maxMemory         uint64
	mutex             sync.Mutex
}

func NewCache(defaultTTL time.Duration, sizeLimit *uint64, memoryLimit *uint64) *Cache {
	cache := new(Cache)
	cache.defaultTTL = defaultTTL
	cache.currentSize = 0
	if sizeLimit == nil {
		var maxSize uint64 = math.MaxUint64
		sizeLimit = &maxSize
	}
	cache.sizeLimit = *sizeLimit
	cache.currentMemoryUsed = 0
	if memoryLimit == nil {
		var memoryLim = uint64(1073741824) //1GB
		memoryLimit = &memoryLim
	}
	cache.maxMemory = *memoryLimit
	return cache
}

func (cache *Cache) Set(key string, value CacheableObject, duration *time.Duration) {
	now := time.Now()
	expiry := now.Add(cache.defaultTTL)

	if duration != nil {
		expiry = now.Add(*duration)
	}
	cache.mutex.Lock()
	overLimit := cache.currentSize+1 > cache.sizeLimit ||
		cache.currentMemoryUsed+uint64(len(value.Body)) > cache.maxMemory
	cache.mutex.Unlock()
	if overLimit {
		cache.Clear()
	}
	cache.mutex.Lock()
	cache.store.Store(key, cacheEntry{&value, expiry})
	cache.currentSize++
	cache.currentMemoryUsed += uint64(len(value.Body))
	cache.mutex.Unlock()
}

func (cache *Cache) Get(key string) (*CacheableObject, bool) {
	val, exists := cache.store.Load(key)
	entry, ok := val.(cacheEntry)
	if !ok {
		cache.Delete(key)
		return nil, false
	}

	if time.Now().After(entry.expiry) {
		cache.Delete(key)
		return nil, false
	}
	return entry.CacheableObject, exists
}

func (cache *Cache) Delete(key string) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	item, exists := cache.store.LoadAndDelete(key)
	if !exists {
		return
	}

	if entry, ok := item.(cacheEntry); ok {
		cache.currentSize--
		cache.currentMemoryUsed -= uint64(len(entry.Body))
	}
}

func (cache *Cache) Clear() {
	cache.mutex.Lock()
	cache.store.Clear()
	cache.currentSize = 0
	cache.currentMemoryUsed = 0
	cache.mutex.Unlock()
}
