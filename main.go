package main

import (
	"CachingProxy/cache"
	"CachingProxy/cachingProxy"
	"CachingProxy/cliInterface"
	"strconv"
	"time"
)

func main() {
	cacheSizeLimit := uint64(100)
	cacheMemoryLimit := uint64(524288000)

	cache := cache.NewCache(5*time.Minute, &cacheSizeLimit, &cacheMemoryLimit)
	port, origin := cliInterface.GetInputFlags()
	portString := strconv.Itoa(port)
	cachingProxy := cachingProxy.NewCacheProxy(cache, origin, portString)
	cachingProxy.ListenAndServe()

}
