---
applyTo: "**/*.go,**/internal/**,**/pkg/**"
description: "Performance optimization guidelines and best practices"
---

# Performance Guidelines

Implement performance best practices to build efficient, scalable Go applications.

## Memory Management

- Minimize allocations in hot paths and frequently called functions
- Reuse objects when possible using sync.Pool for temporary objects
- Preallocate slices and maps when size is known or predictable
- Use value receivers for small structs to avoid pointer overhead
- Avoid unnecessary string conversions and concatenations
- Profile memory usage to identify allocation hotspots
- Use streaming APIs for large data processing

## I/O and Network Optimization

- Use buffered I/O operations for reading and writing files
- Implement connection pooling for database and HTTP clients
- Use context for timeout and cancellation in I/O operations
- Batch database operations when possible
- Implement proper connection lifecycle management
- Use compression for large payloads when appropriate
- Cache frequently accessed data with proper invalidation

## Concurrency and Parallelism

- Use goroutines for concurrent operations but avoid oversubscription
- Implement worker pool patterns for CPU-intensive tasks
- Use buffered channels appropriately to avoid blocking
- Minimize lock contention with smaller critical sections
- Use read-write mutexes when read operations dominate
- Implement graceful shutdown with proper goroutine cleanup
- Profile concurrent code for race conditions and bottlenecks

## Database Performance

- Use prepared statements for repeated queries
- Implement proper database indexing strategies
- Use connection pooling with appropriate limits
- Batch insert/update operations when possible
- Implement pagination for large result sets
- Use database-specific optimization features
- Monitor and log slow queries for optimization

## HTTP and API Performance

- Implement response compression (gzip) for large payloads
- Use HTTP/2 features for improved performance
- Implement proper caching headers and strategies
- Use streaming for large response bodies
- Implement request/response pooling when appropriate
- Set reasonable timeouts for HTTP operations
- Monitor and optimize response times

## Algorithm and Data Structure Optimization

- Choose appropriate data structures for specific use cases
- Implement efficient algorithms for searching and sorting
- Use maps for O(1) lookups instead of linear searches
- Implement lazy loading for expensive computations
- Cache expensive calculations with proper invalidation
- Use binary search for sorted data
- Optimize regular expressions and compile them once

## Profiling and Benchmarking

- Use built-in profiling tools (pprof) for performance analysis
- Write benchmarks for performance-critical code paths
- Profile CPU, memory, and goroutine usage regularly
- Benchmark before and after optimizations to measure impact
- Focus on algorithmic improvements before micro-optimizations
- Use flame graphs to visualize performance bottlenecks
- Implement continuous performance monitoring

## Resource Management

- Implement proper resource cleanup using defer statements
- Close files, connections, and other resources promptly
- Monitor resource usage (file descriptors, memory, connections)
- Implement resource limits and circuit breakers
- Use context for resource lifecycle management
- Monitor and alert on resource exhaustion
- Implement graceful degradation under high load

## Caching Strategies

- Implement multi-level caching (in-memory, Redis, CDN)
- Use appropriate cache eviction policies (LRU, TTL)
- Implement cache warming for critical data
- Monitor cache hit ratios and adjust strategies
- Use cache-aside, write-through, or write-behind patterns
- Implement cache invalidation strategies
- Consider distributed caching for scalability