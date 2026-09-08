package lb

import (
	"net"
	"time"
)

// HealthChecker periodically probes backends with TCP dials.
type HealthChecker struct {
	Pool     *Pool
	Interval time.Duration
	Timeout  time.Duration
}

// Run starts the health check loop until stop is closed.
func (hc *HealthChecker) Run(stop <-chan struct{}) {
	if hc.Interval <= 0 {
		hc.Interval = 3 * time.Second
	}
	if hc.Timeout <= 0 {
		hc.Timeout = time.Second
	}
	ticker := time.NewTicker(hc.Interval)
	defer ticker.Stop()
	hc.checkAll()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			hc.checkAll()
		}
	}
}

func (hc *HealthChecker) checkAll() {
	for _, b := range hc.Pool.Backends() {
		conn, err := net.DialTimeout("tcp", b.Addr, hc.Timeout)
		healthy := err == nil
		if conn != nil {
			conn.Close()
		}
		hc.Pool.SetHealthy(b.Addr, healthy)
	}
}
