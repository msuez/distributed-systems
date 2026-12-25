//go:build integration

package messaging

import (
	"io"
	"net"
	"net/url"
	"sync"
	"testing"
)

// proxy forwards to the broker, so a test can cut the connections or hold the broker's answers.
type proxy struct {
	url      string
	mu       sync.Mutex
	open     []net.Conn
	released chan struct{}
}

func newProxy(t *testing.T) *proxy {
	t.Helper()
	target, err := url.Parse(brokerURL(t))
	if err != nil {
		t.Fatal("AMQP_URL is not a URL")
	}
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	proxied := *target
	proxied.Host = listener.Addr().String()
	p := &proxy{url: proxied.String(), released: make(chan struct{})}
	close(p.released)
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			server, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", target.Host)
			if err != nil {
				_ = client.Close()
				continue
			}
			p.mu.Lock()
			p.open = append(p.open, client, server)
			p.mu.Unlock()
			go func() { _, _ = io.Copy(server, client); _ = server.Close() }()
			go p.answer(client, server)
		}
	}()
	t.Cleanup(func() { _ = listener.Close(); p.cut() })
	return p
}

func (p *proxy) answer(client, server net.Conn) {
	defer func() { _ = client.Close() }()
	buffer := make([]byte, 32*1024)
	for {
		n, err := server.Read(buffer)
		p.mu.Lock()
		released := p.released
		p.mu.Unlock()
		<-released
		if n > 0 {
			if _, writeErr := client.Write(buffer[:n]); writeErr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// hold stops the broker's answers from arriving until release.
func (p *proxy) hold() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.released = make(chan struct{})
}

func (p *proxy) release() {
	p.mu.Lock()
	defer p.mu.Unlock()
	close(p.released)
}

// cut drops every open connection. New ones are accepted.
func (p *proxy) cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, conn := range p.open {
		_ = conn.Close()
	}
	p.open = nil
}
