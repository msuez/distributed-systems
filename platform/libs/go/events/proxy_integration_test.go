//go:build integration

package events

import (
	"context"
	"io"
	"net"
	"sync"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
)

// proxy stands between a client and the broker. The broker advertises its own address, so the
// client has to dial through the proxy rather than be pointed at it.
type proxy struct {
	address, target string
	mu              sync.Mutex
	open            []net.Conn
	up, holding     bool
}

func newProxy(t *testing.T) *proxy {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &proxy{address: listener.Addr().String(), target: brokers(t)}
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			p.forward(client)
		}
	}()
	t.Cleanup(func() { _ = listener.Close(); p.set(false, false) })
	return p
}

func (p *proxy) forward(client net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	server, err := (&net.Dialer{}).DialContext(context.Background(), "tcp", p.target)
	if err != nil || !p.up {
		_ = client.Close()
		return
	}
	p.open = append(p.open, client, server)
	go func() { _, _ = io.Copy(server, client); _ = server.Close() }()
	go p.answer(client, server)
}

// answer passes the broker's answers on, except while holding, when they are lost.
func (p *proxy) answer(client, server net.Conn) {
	defer func() { _ = client.Close() }()
	buffer := make([]byte, 32*1024)
	for {
		n, err := server.Read(buffer)
		p.mu.Lock()
		holding := p.holding
		p.mu.Unlock()
		if n > 0 && !holding {
			if _, writeErr := client.Write(buffer[:n]); writeErr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// set cuts every connection unless the proxy stays up.
func (p *proxy) set(up, holding bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.up, p.holding = up, holding
	if !up {
		for _, conn := range p.open {
			_ = conn.Close()
		}
		p.open = nil
	}
}

func (p *proxy) dialer() kgo.Opt {
	return kgo.Dialer(func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, p.address)
	})
}
