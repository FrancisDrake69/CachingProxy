# CachingProxy

A small learning project that I stumbled over on roadmap.sh(https://roadmap.sh/projects/caching-server), its a simple implementation of an in-memory cache coupled with a simple proxy. Requests get forwarded to an origin URL if there is no cache hit and otherwise the cached value is served. There are also tests for all components, these were largely written with AI but proved very valuable from the start. I used this in another project as well, where I need to serve a lot of images, it was not necessarily needed there but the Caching Proxy handled this stress test very well.

## Features

- Caches responses for GET and HEAD requests
- Forwards all other HTTP methods (POST, PUT, DELETE, etc.) directly to the target server.
- Cache with TTL (Time-to-Live) and size limits, directly for the amount of items stored but also for the memory used.
- Basic cache control using `Cache-Control` headers, `No-Store` is respected.
- Hop by hop headers are filtered out and original headers are being cached and returned with an added `X-Cached` header to indicate if its a cached response
- No external dependencies

## Architecture

- The server intercepts incoming HTTP requests and checks if the response is available in the cache, the key is built from the path requested and the query params used.
- If the response is in the cache, it serves the cached data with an added `X-Cached` header set to true, if there is no hit this is set to false.
- If not, the request is forwarded to the configured `origin`, and the response is cached for future use.
- Caching uses an in-memory `sync.Map` with configurable TTL and size limits, the current memory Limit is 500MB, the item limit is 100 and the TTL is 5min.
- Memory usage tracking is best effort, not perfectly accurate but a good estimate

## Getting Started

### Prerequisites

- Go 1.24.5

### Installation

1. Clone this repository to your local machine

2. cd to it

```bash
   cd CachingProxy
```

3. Run it using:

```bash
   go run main.go --port 8080 --origin http://localhost:8081
```

3. Or build it and then run it

```bash
   go build -o bin

   ./bin/CachingProxy --port 8080 --origin http://localhost:8081
```
