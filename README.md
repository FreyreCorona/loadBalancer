
# Go HTTP Load Balancer 

This is an HTTP Load Balancer written in Go, featuring:

- **Least Connections** load balancing algorithm
- Automatic **health checks** to detect offline backends
- Retry mechanism with fault tolerance
- Transparent backend redirection using `httputil.ReverseProxy`
- High concurrency using `sync/atomic`

