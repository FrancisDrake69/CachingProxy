package cachingProxy

import (
	"CachingProxy/cache"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type CachingProxy struct {
	cache      *cache.Cache
	forwardUrl string
	client     *http.Client
	server     *http.Server
	scheme     string
}

func NewCacheProxy(cache *cache.Cache, forwardUrl string, port string) *CachingProxy {
	cachingProxy := new(CachingProxy)
	cachingProxy.cache = cache
	cachingProxy.forwardUrl = forwardUrl
	cachingProxy.client = new(http.Client)
	cachingProxy.server = &http.Server{Addr: "localhost:" + port, Handler: cachingProxy}
	cachingProxy.scheme = "http"
	return cachingProxy
}

const (
	CACHE_HEADER = "X-Cached"
)

var hopByHopHeaders = map[string]bool{
	"Connection":          true,
	"Keep-Alive":          true,
	"Proxy-Authenticate":  true,
	"Proxy-Authorization": true,
	"TE":                  true,
	"Trailers":            true,
	"Transfer-Encoding":   true,
	"Upgrade":             true,
}

func (c *CachingProxy) writeResponse(resp *http.Response, rw http.ResponseWriter) {
	defer resp.Body.Close()
	headers := resp.Header
	for key, values := range headers {
		if hopByHopHeaders[key] {
			continue
		}
		for _, val := range values {
			rw.Header().Add(key, val)
		}
	}
	rw.Header().Add(CACHE_HEADER, "false")
	rw.WriteHeader(resp.StatusCode)
	_, copyErr := io.Copy(rw, resp.Body)
	if copyErr != nil {
		fmt.Println("Error streaming response to client:", copyErr)
		return
	}

}

func (c *CachingProxy) forward(req *http.Request) *http.Response {
	request := req.Clone(req.Context())

	target, _ := url.Parse(c.forwardUrl)
	request.URL.Scheme = target.Scheme
	request.URL.Host = target.Host
	request.Host = target.Host
	request.RequestURI = ""

	resp, err := c.client.Do(request)
	if err != nil {
		return &http.Response{
			StatusCode: http.StatusBadGateway,
			Status:     "Bad Gateway",
			Body:       io.NopCloser(bytes.NewBuffer(nil)), // IMPORTANT FIX
			Header:     make(http.Header),
		}
	}
	return resp
}

func (c *CachingProxy) serveCache(key *string, rw http.ResponseWriter) bool {
	cacheEntry, exists := c.cache.Get(*key)
	if exists {
		rw.Header().Add(CACHE_HEADER, "true")
		for key, values := range cacheEntry.Header {
			for _, val := range values {
				if hopByHopHeaders[key] {
					continue
				}
				rw.Header().Add(key, val)
			}
		}
		rw.WriteHeader(cacheEntry.StatusCode)
		_, err := rw.Write(cacheEntry.Body)
		if err != nil {
			http.Error(rw, "Internal Server Error", http.StatusInternalServerError)
			return false
		}
		return true
	}
	return false
}
func (c *CachingProxy) forwardAndCache(req *http.Request, cacheKey *string, rw http.ResponseWriter) {
	request := req.Clone(req.Context())
	target, _ := url.Parse(c.forwardUrl)
	request.URL.Scheme = target.Scheme
	request.URL.Host = target.Host
	request.Host = target.Host
	request.RequestURI = ""

	resp, err := c.client.Do(request)
	if err != nil {
		http.Error(rw, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for key, values := range resp.Header {
		if hopByHopHeaders[key] {
			continue
		}
		for _, val := range values {
			rw.Header().Add(key, val)
		}
	}
	rw.Header().Add(CACHE_HEADER, "false")
	rw.WriteHeader(resp.StatusCode)

	var buffer bytes.Buffer
	tee := io.TeeReader(resp.Body, &buffer)

	_, copyErr := io.Copy(rw, tee)
	if copyErr != nil {
		fmt.Println("Error streaming response to client:", copyErr)
		return
	}
	shouldCache := resp.Header.Get("Cache-Control")
	if shouldCache == "No-Store" {
		return
	}
	c.cache.Set(*cacheKey, cache.CacheableObject{StatusCode: resp.StatusCode, Header: resp.Header.Clone(), Body: buffer.Bytes()}, nil)
}

func (c *CachingProxy) serveCacheIfAvailable(req *http.Request, rw http.ResponseWriter) {

	cacheKey := req.URL.Path + req.URL.RawQuery
	if c.serveCache(&cacheKey, rw) {
		return
	} else {
		c.forwardAndCache(req, &cacheKey, rw)
	}
}

func (c *CachingProxy) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet, http.MethodHead:
		c.serveCacheIfAvailable(req, rw)
	default:
		resp := c.forward(req)
		if resp == nil {
			http.Error(rw, "Bad Request", http.StatusBadRequest)
		}
		c.writeResponse(resp, rw)
	}
}

func (c *CachingProxy) ListenAndServe() {

	err := c.server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
	}

}
