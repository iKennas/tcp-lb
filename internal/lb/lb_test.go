package lb_test

import (
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/iKennas/tcp-lb/internal/lb"
)

func startEchoBackend(t *testing.T, hits *atomic.Int32) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				hits.Add(1)
				io.Copy(conn, conn)
			}(c)
		}
	}()
	return ln.Addr().String()
}

func TestRoundRobin(t *testing.T) {
	var h1, h2 atomic.Int32
	b1 := startEchoBackend(t, &h1)
	b2 := startEchoBackend(t, &h2)

	pool := lb.NewPool(lb.RoundRobin, b1, b2)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	proxy := &lb.Proxy{Pool: pool}
	go proxy.ServeListener(ln)

	addr := ln.Addr().String()
	for i := 0; i < 4; i++ {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		conn.Write([]byte("ping"))
		buf := make([]byte, 4)
		io.ReadFull(conn, buf)
		conn.Close()
	}
	if h1.Load()+h2.Load() != 4 {
		t.Fatalf("hits %d %d", h1.Load(), h2.Load())
	}
}

func TestLeastConn(t *testing.T) {
	b := startEchoBackend(t, &atomic.Int32{})
	pool := lb.NewPool(lb.LeastConn, b)
	if pool.Next() == nil {
		t.Fatal("expected backend")
	}
}

func TestHealthChecker(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()

	pool := lb.NewPool(lb.RoundRobin, ln.Addr().String(), "127.0.0.1:1")
	stop := make(chan struct{})
	hc := &lb.HealthChecker{Pool: pool, Interval: 50 * time.Millisecond, Timeout: 100 * time.Millisecond}
	go hc.Run(stop)
	time.Sleep(250 * time.Millisecond)
	close(stop)

	foundHealthy := false
	for _, b := range pool.Backends() {
		if b.Addr == ln.Addr().String() && b.Healthy.Load() {
			foundHealthy = true
		}
	}
	if !foundHealthy {
		t.Fatal("expected backend to be marked healthy")
	}
}
