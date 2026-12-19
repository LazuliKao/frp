package server

// RuntimeStats reports the number of online clients and registered proxies in a service.
type RuntimeStats struct {
	ClientCount int
	ProxyCount  int
}

// RuntimeStats reads instance-local state without requiring the dashboard or metrics.
// Client and proxy counts are sampled independently while the service is running.
func (svr *Service) RuntimeStats() RuntimeStats {
	return RuntimeStats{
		ClientCount: svr.clientRegistry.OnlineCount(),
		ProxyCount:  svr.pxyManager.Count(),
	}
}
