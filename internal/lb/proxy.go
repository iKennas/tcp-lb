package lb

import (
	"io"
	"net"
	"sync"
)

// Proxy is a layer-4 TCP load balancer.
type Proxy struct {
	ListenAddr string
	Pool       *Pool
}

// Serve accepts client connections and forwards to backends.
func (p *Proxy) Serve() error {
	ln, err := net.Listen("tcp", p.ListenAddr)
	if err != nil {
		return err
	}
	return p.ServeListener(ln)
}

// ServeListener serves on an existing listener (useful for tests).
func (p *Proxy) ServeListener(ln net.Listener) error {
	for {
		client, err := ln.Accept()
		if err != nil {
			continue
		}
		go p.handle(client)
	}
}

func (p *Proxy) handle(client net.Conn) {
	defer client.Close()
	backend := p.Pool.Next()
	if backend == nil {
		return
	}
	backend.IncConn()
	defer backend.DecConn()

	upstream, err := net.Dial("tcp", backend.Addr)
	if err != nil {
		p.Pool.SetHealthy(backend.Addr, false)
		return
	}
	defer upstream.Close()

	var wg sync.WaitGroup
	wg.Add(2)
	copy := func(dst, src net.Conn) {
		defer wg.Done()
		_, _ = io.Copy(dst, src)
		if c, ok := dst.(*net.TCPConn); ok {
			_ = c.CloseWrite()
		}
	}
	go copy(upstream, client)
	go copy(client, upstream)
	wg.Wait()
}
