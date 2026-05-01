## Usage Instructions

1. **Create the directory structure:**

   ```bash
   chmod +x scripts/setup-www.sh
   ./scripts/setup-www.sh
   ```

2. **Build and run:**

   ```bash
   make build
   ./muhiserve --port 8080 --root ./www
   ```

3. **Using Docker:**

   ```bash
   make docker-build
   make docker-run
   ```

4. **Environment variables:**
   ```bash
   export PORT=9090
   export ROOT_DIR=/var/www/static
   export CACHE_MAX_AGE=48h
   export ENABLE_CORS=false
   ./muhiserve
   ```

## Key Features Implemented

1. **In-Memory Caching**: LRU-based cache with configurable size limits
2. **ETag Support**: Strong and weak ETags with conditional requests
3. **Gzip Compression**: Automatic compression for text-based content
4. **CORS Support**: Configurable Cross-Origin Resource Sharing
5. **Context Propagation**: Request-scoped context with timing information
6. **Security Features**: Directory traversal protection, proper headers
7. **Graceful Shutdown**: Proper handling of system signals
8. **Health Check**: Built-in health monitoring endpoint
9. **Logging**: Structured logging with request details
10. **Cache Management**: Endpoints for cache statistics and clearing
11. **Docker Support**: Multi-stage Docker build with health checks
