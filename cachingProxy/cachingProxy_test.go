package cachingProxy

import (
	"CachingProxy/cache"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func setupProxy(t *testing.T, upstreamHandler http.HandlerFunc) (*CachingProxy, *httptest.Server) {
	upstream := httptest.NewServer(upstreamHandler)

	cacheSizeLimit := uint64(5)
	cacheMemoryLimit := uint64(128)
	c := cache.NewCache(time.Second*10, &cacheSizeLimit, &cacheMemoryLimit)
	proxy := NewCacheProxy(c, upstream.URL, "0")
	proxy.client = upstream.Client()

	return proxy, upstream
}

func TestGET_ForwardsAndCaches(t *testing.T) {
	callCount := 0

	proxy, upstream := setupProxy(t, func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello"))
	})
	defer upstream.Close()

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	proxy.ServeHTTP(rec, req)

	resp := rec.Result()
	body, _ := io.ReadAll(resp.Body)

	if callCount != 1 {
		t.Fatalf("expected upstream to be called once, got %d", callCount)
	}

	if string(body) != "hello" {
		t.Fatalf("expected body 'hello', got %s", string(body))
	}

	if resp.Header.Get(CACHE_HEADER) != "false" {
		t.Fatalf("expected X-Cached false")
	}
}

func TestGET_SecondCallServedFromCache(t *testing.T) {
	callCount := 0

	proxy, upstream := setupProxy(t, func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("cached"))
	})
	defer upstream.Close()

	req := httptest.NewRequest(http.MethodGet, "/cache", nil)

	// First request
	rec1 := httptest.NewRecorder()
	proxy.ServeHTTP(rec1, req)

	// Second request
	rec2 := httptest.NewRecorder()
	proxy.ServeHTTP(rec2, req)

	if callCount != 1 {
		t.Fatalf("expected upstream to be called once, got %d", callCount)
	}

	if rec2.Result().Header.Get(CACHE_HEADER) != "true" {
		t.Fatalf("expected second request to be served from cache")
	}
}

func TestGET_NoStore_NotCached(t *testing.T) {
	callCount := 0

	proxy, upstream := setupProxy(t, func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Cache-Control", "No-Store")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("no-store"))
	})
	defer upstream.Close()

	req := httptest.NewRequest(http.MethodGet, "/nostore", nil)

	rec1 := httptest.NewRecorder()
	proxy.ServeHTTP(rec1, req)

	rec2 := httptest.NewRecorder()
	proxy.ServeHTTP(rec2, req)

	if callCount != 2 {
		t.Fatalf("expected upstream to be called twice, got %d", callCount)
	}
}

func TestPOST_NotCached(t *testing.T) {
	callCount := 0

	proxy, upstream := setupProxy(t, func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("posted"))
	})
	defer upstream.Close()

	req := httptest.NewRequest(http.MethodPost, "/post", nil)

	rec1 := httptest.NewRecorder()
	proxy.ServeHTTP(rec1, req)

	rec2 := httptest.NewRecorder()
	proxy.ServeHTTP(rec2, req)

	if callCount != 2 {
		t.Fatalf("expected POST not to be cached")
	}
}

func TestHopByHopHeadersStripped(t *testing.T) {
	proxy, upstream := setupProxy(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Custom-Header", "value")
		w.WriteHeader(http.StatusOK)
	})
	defer upstream.Close()

	req := httptest.NewRequest(http.MethodGet, "/headers", nil)
	rec := httptest.NewRecorder()

	proxy.ServeHTTP(rec, req)

	resp := rec.Result()

	if resp.Header.Get("Connection") != "" {
		t.Fatalf("expected hop-by-hop header to be stripped")
	}

	if resp.Header.Get("Custom-Header") != "value" {
		t.Fatalf("expected custom header to be preserved")
	}
}
